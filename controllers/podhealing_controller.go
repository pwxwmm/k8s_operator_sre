/*
Copyright 2025 mmwei3.

Licensed under the Apache License, Version 2.0 (the "License");
you may not use this file except in compliance with the License.
You may obtain a copy of the License at

    http://www.apache.org/licenses/LICENSE-2.0

Unless required by applicable law or agreed to in writing, software
distributed under the License is distributed on an "AS IS" BASIS,
WITHOUT WARRANTIES OR CONDITIONS OF ANY KIND, either express or implied.
See the License for the specific language governing permissions and
limitations under the License.
*/

package controllers

import (
	"context"
	"time"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/event"
	"sigs.k8s.io/controller-runtime/pkg/predicate"

	selfhealingv1alpha1 "github.com/pwxwmm/k8s_operator_sre/api/v1alpha1"
)

// PodHealingReconciler reconciles Pod objects for self-healing
type PodHealingReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
}

//+kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=selfhealing.mmwei3.io,resources=selfhealingpolicies,verbs=get;list;watch

// Reconcile handles Pod events for self-healing
func (r *PodHealingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := r.Log.WithValues("pod", req.NamespacedName)

	// 获取 Pod
	var pod corev1.Pod
	if err := r.Get(ctx, req.NamespacedName, &pod); err != nil {
		log.Error(err, "unable to fetch Pod")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// 检查 Pod 是否应该被监控
	if !r.shouldMonitorPod(&pod) {
		return ctrl.Result{}, nil
	}

	log.Info("processing pod for self-healing", "pod", pod.Name, "phase", pod.Status.Phase)

	// 获取所有相关的 SelfHealingPolicy
	policies, err := r.getRelevantPolicies(ctx, &pod)
	if err != nil {
		log.Error(err, "unable to get relevant policies")
		return ctrl.Result{}, err
	}

	// 对每个策略检查是否需要修复
	for _, policy := range policies {
		if err := r.checkAndHealPod(ctx, &pod, &policy); err != nil {
			log.Error(err, "error checking and healing pod", "policy", policy.Name)
		}
	}

	return ctrl.Result{}, nil
}

// shouldMonitorPod 检查 Pod 是否应该被监控
func (r *PodHealingReconciler) shouldMonitorPod(pod *corev1.Pod) bool {
	// 跳过已删除的 Pod
	if pod.DeletionTimestamp != nil {
		return false
	}

	// 跳过系统 Pod（可选）
	if pod.Namespace == "kube-system" || pod.Namespace == "kube-public" {
		return false
	}

	// 检查是否为 DaemonSet Pod（重点关注）
	if pod.OwnerReferences != nil {
		for _, owner := range pod.OwnerReferences {
			if owner.Kind == "DaemonSet" {
				return true
			}
		}
	}

	// 检查是否有特定标签
	if pod.Labels != nil {
		// 监控 node_exporter、npu_exporter 等关键组件
		if app, exists := pod.Labels["app"]; exists {
			switch app {
			case "node-exporter", "npu-exporter", "cadvisor":
				return true
			}
		}
	}

	return true
}

// getRelevantPolicies 获取与 Pod 相关的修复策略
func (r *PodHealingReconciler) getRelevantPolicies(ctx context.Context, pod *corev1.Pod) ([]selfhealingv1alpha1.SelfHealingPolicy, error) {
	var policies selfhealingv1alpha1.SelfHealingPolicyList
	
	// 获取所有 SelfHealingPolicy
	if err := r.List(ctx, &policies); err != nil {
		return nil, err
	}

	var relevantPolicies []selfhealingv1alpha1.SelfHealingPolicy
	
	// 过滤出与 Pod 相关的策略
	for _, policy := range policies.Items {
		if !policy.Spec.Enabled || policy.Spec.TargetType != "Pod" {
			continue
		}

		// 检查命名空间匹配
		if len(policy.Spec.TargetSelector.Namespaces) > 0 {
			namespaceMatched := false
			for _, ns := range policy.Spec.TargetSelector.Namespaces {
				if ns == pod.Namespace {
					namespaceMatched = true
					break
				}
			}
			if !namespaceMatched {
				continue
			}
		}

		// 检查标签匹配
		if r.matchesPodSelector(pod, &policy.Spec.TargetSelector) {
			relevantPolicies = append(relevantPolicies, policy)
		}
	}

	return relevantPolicies, nil
}

// matchesPodSelector 检查 Pod 是否匹配选择器
func (r *PodHealingReconciler) matchesPodSelector(pod *corev1.Pod, selector *selfhealingv1alpha1.TargetSelector) bool {
	if pod.Labels == nil {
		return false
	}

	// 检查标签匹配
	for key, value := range selector.MatchLabels {
		if pod.Labels[key] != value {
			return false
		}
	}

	return true
}

// checkAndHealPod 检查并修复 Pod
func (r *PodHealingReconciler) checkAndHealPod(ctx context.Context, pod *corev1.Pod, policy *selfhealingv1alpha1.SelfHealingPolicy) error {
	log := r.Log.WithValues("pod", pod.Name, "policy", policy.Name)

	// 检查 Pod 状态
	podStatus := r.getPodStatus(pod)
	log.Info("pod status", "status", podStatus)

	// 遍历策略规则
	for _, rule := range policy.Spec.Rules {
		if !rule.Enabled {
			continue
		}

		// 检查是否匹配条件
		if r.matchesCondition(pod, podStatus, &rule.Condition) {
			log.Info("condition matched, executing healing action", "rule", rule.Name)
			
			// 执行修复动作
			if err := r.executeHealingAction(ctx, pod, &rule.Action); err != nil {
				log.Error(err, "error executing healing action", "rule", rule.Name)
				return err
			}

			// 记录事件
			r.recordEvent(pod, "SelfHealing", "Pod healing action executed", "Normal")
		}
	}

	return nil
}

// getPodStatus 获取 Pod 状态
func (r *PodHealingReconciler) getPodStatus(pod *corev1.Pod) string {
	// 检查 Pod 阶段
	switch pod.Status.Phase {
	case corev1.PodPending:
		return "Pending"
	case corev1.PodRunning:
		// 进一步检查容器状态
		for _, containerStatus := range pod.Status.ContainerStatuses {
			if containerStatus.RestartCount > 0 {
				return "Restarting"
			}
			if !containerStatus.Ready {
				return "NotReady"
			}
		}
		return "Running"
	case corev1.PodSucceeded:
		return "Succeeded"
	case corev1.PodFailed:
		return "Failed"
	default:
		return "Unknown"
	}
}

// matchesCondition 检查是否匹配条件
func (r *PodHealingReconciler) matchesCondition(pod *corev1.Pod, status string, condition *selfhealingv1alpha1.DetectionCondition) bool {
	switch condition.Type {
	case "PodStatus":
		return condition.Status == status
	case "LogKeyword":
		// 这里应该检查 Pod 日志中的关键字
		// 简化实现，实际需要读取 Pod 日志
		return false
	default:
		return false
	}
}

// executeHealingAction 执行修复动作
func (r *PodHealingReconciler) executeHealingAction(ctx context.Context, pod *corev1.Pod, action *selfhealingv1alpha1.HealingAction) error {
	log := r.Log.WithValues("pod", pod.Name, "action", action.Type)

	switch action.Type {
	case "DeletePod":
		log.Info("deleting pod for self-healing")
		return r.Delete(ctx, pod)
	default:
		log.Info("unsupported action type", "type", action.Type)
		return nil
	}
}

// recordEvent 记录事件
func (r *PodHealingReconciler) recordEvent(pod *corev1.Pod, reason, message, eventType string) {
	// 这里应该记录 Kubernetes 事件
	// 简化实现
	r.Log.Info("recording event", "pod", pod.Name, "reason", reason, "message", message, "type", eventType)
}

// SetupWithManager sets up the controller with the Manager.
func (r *PodHealingReconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.Log = mgr.GetLogger().WithName("podhealing-controller")

	// 创建谓词，只处理感兴趣的 Pod 事件
	podPredicate := predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool {
			return r.shouldMonitorPod(e.Object.(*corev1.Pod))
		},
		UpdateFunc: func(e event.UpdateEvent) bool {
			return r.shouldMonitorPod(e.ObjectNew.(*corev1.Pod))
		},
		DeleteFunc: func(e event.DeleteEvent) bool {
			return false // 不处理删除事件
		},
		GenericFunc: func(e event.GenericEvent) bool {
			return false // 不处理通用事件
		},
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Pod{}).
		WithEventFilter(podPredicate).
		Complete(r)
}

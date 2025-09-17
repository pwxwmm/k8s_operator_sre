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
	"fmt"
	"time"

	"github.com/go-logr/logr"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	ctrl "sigs.k8s.io/controller-runtime"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	selfhealingv1alpha1 "github.com/pwxwmm/k8s_operator_sre/api/v1alpha1"
	"github.com/pwxwmm/k8s_operator_sre/pkg/detection"
	"github.com/pwxwmm/k8s_operator_sre/pkg/healing"
)

// SelfHealingPolicyReconciler reconciles a SelfHealingPolicy object
type SelfHealingPolicyReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
}

//+kubebuilder:rbac:groups=selfhealing.mmwei3.io,resources=selfhealingpolicies,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=selfhealing.mmwei3.io,resources=selfhealingpolicies/status,verbs=get;update;patch
//+kubebuilder:rbac:groups=selfhealing.mmwei3.io,resources=selfhealingpolicies/finalizers,verbs=update
//+kubebuilder:rbac:groups=core,resources=pods,verbs=get;list;watch;create;update;patch;delete
//+kubebuilder:rbac:groups=core,resources=nodes,verbs=get;list;watch;create;update;patch
//+kubebuilder:rbac:groups=apps,resources=daemonsets,verbs=get;list;watch
//+kubebuilder:rbac:groups=apps,resources=deployments,verbs=get;list;watch

// Reconcile is part of the main kubernetes reconciliation loop which aims to
// move the current state of the cluster closer to the desired state.
func (r *SelfHealingPolicyReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := r.Log.WithValues("selfhealingpolicy", req.NamespacedName)

	// 获取 SelfHealingPolicy 资源
	var policy selfhealingv1alpha1.SelfHealingPolicy
	if err := r.Get(ctx, req.NamespacedName, &policy); err != nil {
		log.Error(err, "unable to fetch SelfHealingPolicy")
		// 如果资源不存在，忽略错误
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	// 检查策略是否启用
	if !policy.Spec.Enabled {
		log.Info("SelfHealingPolicy is disabled, skipping reconciliation")
		return ctrl.Result{}, nil
	}

	// 更新状态
	if err := r.updatePolicyStatus(ctx, &policy); err != nil {
		log.Error(err, "unable to update policy status")
		return ctrl.Result{}, err
	}

	// 根据目标类型执行不同的处理逻辑
	switch policy.Spec.TargetType {
	case "Pod":
		return r.reconcilePodPolicy(ctx, &policy)
	case "Node":
		return r.reconcileNodePolicy(ctx, &policy)
	default:
		log.Error(fmt.Errorf("unsupported target type: %s", policy.Spec.TargetType), "unsupported target type")
		return ctrl.Result{}, nil
	}
}

// reconcilePodPolicy 处理 Pod 相关的修复策略
func (r *SelfHealingPolicyReconciler) reconcilePodPolicy(ctx context.Context, policy *selfhealingv1alpha1.SelfHealingPolicy) (ctrl.Result, error) {
	log := r.Log.WithValues("selfhealingpolicy", policy.Name, "targetType", "Pod")

	// 获取匹配的 Pod 列表
	pods, err := r.getMatchingPods(ctx, policy)
	if err != nil {
		log.Error(err, "unable to get matching pods")
		return ctrl.Result{}, err
	}

	log.Info("found matching pods", "count", len(pods))

	// 对每个 Pod 执行检测和修复
	for _, pod := range pods {
		if err := r.processPod(ctx, policy, pod); err != nil {
			log.Error(err, "unable to process pod", "pod", pod.Name, "namespace", pod.Namespace)
			// 继续处理其他 Pod，不因为一个 Pod 的错误而停止
		}
	}

	// 设置重新协调时间
	return ctrl.Result{RequeueAfter: 30 * time.Second}, nil
}

// reconcileNodePolicy 处理节点相关的修复策略
func (r *SelfHealingPolicyReconciler) reconcileNodePolicy(ctx context.Context, policy *selfhealingv1alpha1.SelfHealingPolicy) (ctrl.Result, error) {
	log := r.Log.WithValues("selfhealingpolicy", policy.Name, "targetType", "Node")

	// 获取匹配的节点列表
	nodes, err := r.getMatchingNodes(ctx, policy)
	if err != nil {
		log.Error(err, "unable to get matching nodes")
		return ctrl.Result{}, err
	}

	log.Info("found matching nodes", "count", len(nodes))

	// 对每个节点执行检测和修复
	for _, node := range nodes {
		if err := r.processNode(ctx, policy, node); err != nil {
			log.Error(err, "unable to process node", "node", node.Name)
			// 继续处理其他节点
		}
	}

	// 设置重新协调时间
	return ctrl.Result{RequeueAfter: 60 * time.Second}, nil
}

// getMatchingPods 获取匹配策略的 Pod 列表
func (r *SelfHealingPolicyReconciler) getMatchingPods(ctx context.Context, policy *selfhealingv1alpha1.SelfHealingPolicy) ([]client.Object, error) {
	// 这里应该实现根据 TargetSelector 获取匹配的 Pod
	// 为了简化，这里返回空列表，实际实现需要根据标签选择器等条件查询
	return []client.Object{}, nil
}

// getMatchingNodes 获取匹配策略的节点列表
func (r *SelfHealingPolicyReconciler) getMatchingNodes(ctx context.Context, policy *selfhealingv1alpha1.SelfHealingPolicy) ([]client.Object, error) {
	// 这里应该实现根据 TargetSelector 获取匹配的节点
	// 为了简化，这里返回空列表，实际实现需要根据节点选择器等条件查询
	return []client.Object{}, nil
}

// processPod 处理单个 Pod 的检测和修复
func (r *SelfHealingPolicyReconciler) processPod(ctx context.Context, policy *selfhealingv1alpha1.SelfHealingPolicy, pod client.Object) error {
	log := r.Log.WithValues("pod", pod.GetName(), "namespace", pod.GetNamespace())

	// 遍历策略中的所有规则
	for _, rule := range policy.Spec.Rules {
		if !rule.Enabled {
			continue
		}

		// 执行检测
		detector := detection.NewDetector(r.Client, r.Log)
		isMatched, err := detector.DetectPodCondition(ctx, pod, rule.Condition)
		if err != nil {
			log.Error(err, "error detecting pod condition", "rule", rule.Name)
			continue
		}

		if isMatched {
			log.Info("pod condition matched, executing healing action", "rule", rule.Name)
			
			// 执行修复动作
			healer := healing.NewHealer(r.Client, r.Log)
			if err := healer.ExecutePodAction(ctx, pod, rule.Action); err != nil {
				log.Error(err, "error executing healing action", "rule", rule.Name)
				return err
			}

			// 记录修复事件
			if err := r.recordHealingEvent(ctx, policy, rule, pod.GetName(), "Pod"); err != nil {
				log.Error(err, "error recording healing event")
			}
		}
	}

	return nil
}

// processNode 处理单个节点的检测和修复
func (r *SelfHealingPolicyReconciler) processNode(ctx context.Context, policy *selfhealingv1alpha1.SelfHealingPolicy, node client.Object) error {
	log := r.Log.WithValues("node", node.GetName())

	// 遍历策略中的所有规则
	for _, rule := range policy.Spec.Rules {
		if !rule.Enabled {
			continue
		}

		// 执行检测
		detector := detection.NewDetector(r.Client, r.Log)
		isMatched, err := detector.DetectNodeCondition(ctx, node, rule.Condition)
		if err != nil {
			log.Error(err, "error detecting node condition", "rule", rule.Name)
			continue
		}

		if isMatched {
			log.Info("node condition matched, executing healing action", "rule", rule.Name)
			
			// 执行修复动作
			healer := healing.NewHealer(r.Client, r.Log)
			if err := healer.ExecuteNodeAction(ctx, node, rule.Action); err != nil {
				log.Error(err, "error executing healing action", "rule", rule.Name)
				return err
			}

			// 记录修复事件
			if err := r.recordHealingEvent(ctx, policy, rule, node.GetName(), "Node"); err != nil {
				log.Error(err, "error recording healing event")
			}
		}
	}

	return nil
}

// updatePolicyStatus 更新策略状态
func (r *SelfHealingPolicyReconciler) updatePolicyStatus(ctx context.Context, policy *selfhealingv1alpha1.SelfHealingPolicy) error {
	// 设置状态为 Active
	policy.Status.Status = "Active"
	policy.Status.LastUpdated = time.Now()

	// 更新状态
	return r.Status().Update(ctx, policy)
}

// recordHealingEvent 记录修复事件
func (r *SelfHealingPolicyReconciler) recordHealingEvent(ctx context.Context, policy *selfhealingv1alpha1.SelfHealingPolicy, rule selfhealingv1alpha1.SelfHealingRule, target, targetType string) error {
	event := &selfhealingv1alpha1.SelfHealingEvent{
		ObjectMeta: ctrl.ObjectMeta{
			Name:      fmt.Sprintf("%s-%s-%d", policy.Name, rule.Name, time.Now().Unix()),
			Namespace: policy.Namespace,
		},
		EventType:   "Action",
		Target:      target,
		PolicyName:  policy.Name,
		RuleName:    rule.Name,
		Timestamp:   time.Now(),
		Author:      policy.Spec.Author,
		Details: map[string]string{
			"targetType": targetType,
			"actionType": rule.Action.Type,
		},
	}

	// 设置 owner reference
	if err := controllerutil.SetControllerReference(policy, event, r.Scheme); err != nil {
		return err
	}

	return r.Create(ctx, event)
}

// SetupWithManager sets up the controller with the Manager.
func (r *SelfHealingPolicyReconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.Log = mgr.GetLogger().WithName("selfhealingpolicy-controller")
	
	return ctrl.NewControllerManagedBy(mgr).
		For(&selfhealingv1alpha1.SelfHealingPolicy{}).
		Complete(r)
}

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
	"strings"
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

// NodeHealingReconciler reconciles Node objects for self-healing
type NodeHealingReconciler struct {
	client.Client
	Scheme *runtime.Scheme
	Log    logr.Logger
}

//+kubebuilder:rbac:groups=core,resources=nodes,verbs=get;list;watch;create;update;patch
//+kubebuilder:rbac:groups=selfhealing.mmwei3.io,resources=selfhealingpolicies,verbs=get;list;watch

// Reconcile handles Node events for self-healing
func (r *NodeHealingReconciler) Reconcile(ctx context.Context, req ctrl.Request) (ctrl.Result, error) {
	log := r.Log.WithValues("node", req.NamespacedName)

	// 获取节点
	var node corev1.Node
	if err := r.Get(ctx, req.NamespacedName, &node); err != nil {
		log.Error(err, "unable to fetch Node")
		return ctrl.Result{}, client.IgnoreNotFound(err)
	}

	log.Info("processing node for self-healing", "node", node.Name)

	// 获取所有相关的 SelfHealingPolicy
	policies, err := r.getRelevantPolicies(ctx, &node)
	if err != nil {
		log.Error(err, "unable to get relevant policies")
		return ctrl.Result{}, err
	}

	// 对每个策略检查是否需要修复
	for _, policy := range policies {
		if err := r.checkAndHealNode(ctx, &node, &policy); err != nil {
			log.Error(err, "error checking and healing node", "policy", policy.Name)
		}
	}

	return ctrl.Result{}, nil
}

// getRelevantPolicies 获取与节点相关的修复策略
func (r *NodeHealingReconciler) getRelevantPolicies(ctx context.Context, node *corev1.Node) ([]selfhealingv1alpha1.SelfHealingPolicy, error) {
	var policies selfhealingv1alpha1.SelfHealingPolicyList
	
	// 获取所有 SelfHealingPolicy
	if err := r.List(ctx, &policies); err != nil {
		return nil, err
	}

	var relevantPolicies []selfhealingv1alpha1.SelfHealingPolicy
	
	// 过滤出与节点相关的策略
	for _, policy := range policies.Items {
		if !policy.Spec.Enabled || policy.Spec.TargetType != "Node" {
			continue
		}

		// 检查节点选择器匹配
		if r.matchesNodeSelector(node, &policy.Spec.TargetSelector) {
			relevantPolicies = append(relevantPolicies, policy)
		}
	}

	return relevantPolicies, nil
}

// matchesNodeSelector 检查节点是否匹配选择器
func (r *NodeHealingReconciler) matchesNodeSelector(node *corev1.Node, selector *selfhealingv1alpha1.TargetSelector) bool {
	// 如果没有节点选择器，匹配所有节点
	if len(selector.NodeSelector) == 0 {
		return true
	}

	// 检查节点标签匹配
	for key, value := range selector.NodeSelector {
		if node.Labels[key] != value {
			return false
		}
	}

	return true
}

// checkAndHealNode 检查并修复节点
func (r *NodeHealingReconciler) checkAndHealNode(ctx context.Context, node *corev1.Node, policy *selfhealingv1alpha1.SelfHealingPolicy) error {
	log := r.Log.WithValues("node", node.Name, "policy", policy.Name)

	// 检查节点状态
	nodeStatus := r.getNodeStatus(node)
	log.Info("node status", "status", nodeStatus)

	// 遍历策略规则
	for _, rule := range policy.Spec.Rules {
		if !rule.Enabled {
			continue
		}

		// 检查是否匹配条件
		if r.matchesCondition(node, nodeStatus, &rule.Condition) {
			log.Info("condition matched, executing healing action", "rule", rule.Name)
			
			// 执行修复动作
			if err := r.executeHealingAction(ctx, node, &rule.Action); err != nil {
				log.Error(err, "error executing healing action", "rule", rule.Name)
				return err
			}

			// 记录事件
			r.recordEvent(node, "SelfHealing", "Node healing action executed", "Normal")
		}
	}

	return nil
}

// getNodeStatus 获取节点状态
func (r *NodeHealingReconciler) getNodeStatus(node *corev1.Node) string {
	// 检查节点条件
	for _, condition := range node.Status.Conditions {
		switch condition.Type {
		case corev1.NodeReady:
			if condition.Status == corev1.ConditionFalse {
				return "NotReady"
			}
		case corev1.NodeMemoryPressure:
			if condition.Status == corev1.ConditionTrue {
				return "MemoryPressure"
			}
		case corev1.NodeDiskPressure:
			if condition.Status == corev1.ConditionTrue {
				return "DiskPressure"
			}
		case corev1.NodePIDPressure:
			if condition.Status == corev1.ConditionTrue {
				return "PIDPressure"
			}
		}
	}

	return "Ready"
}

// matchesCondition 检查是否匹配条件
func (r *NodeHealingReconciler) matchesCondition(node *corev1.Node, status string, condition *selfhealingv1alpha1.DetectionCondition) bool {
	switch condition.Type {
	case "NodeStatus":
		return condition.Status == status
	case "LogKeyword":
		// 检查节点日志关键字
		return r.checkNodeLogKeywords(node, condition.LogKeywords)
	default:
		return false
	}
}

// checkNodeLogKeywords 检查节点日志关键字
func (r *NodeHealingReconciler) checkNodeLogKeywords(node *corev1.Node, keywords []string) bool {
	// 这里应该读取节点日志并检查关键字
	// 简化实现，实际需要访问节点日志或通过其他方式获取日志信息
	
	// 示例：检查节点事件中的关键字
	for _, event := range node.Status.Conditions {
		for _, keyword := range keywords {
			if strings.Contains(strings.ToLower(event.Message), strings.ToLower(keyword)) {
				return true
			}
		}
	}

	return false
}

// executeHealingAction 执行修复动作
func (r *NodeHealingReconciler) executeHealingAction(ctx context.Context, node *corev1.Node, action *selfhealingv1alpha1.HealingAction) error {
	log := r.Log.WithValues("node", node.Name, "action", action.Type)

	switch action.Type {
	case "RestartService":
		log.Info("restarting service on node", "service", action.ServiceName)
		return r.restartServiceOnNode(ctx, node, action.ServiceName)
	case "DrainNode":
		log.Info("draining node")
		return r.drainNode(ctx, node)
	case "ExecuteScript":
		log.Info("executing script on node", "script", action.Script)
		return r.executeScriptOnNode(ctx, node, action.Script, action.ScriptType)
	default:
		log.Info("unsupported action type", "type", action.Type)
		return nil
	}
}

// restartServiceOnNode 在节点上重启服务
func (r *NodeHealingReconciler) restartServiceOnNode(ctx context.Context, node *corev1.Node, serviceName string) error {
	// 这里应该通过 SSH 或 DaemonSet 在节点上执行 systemctl restart 命令
	// 简化实现，实际需要实现远程执行逻辑
	
	log := r.Log.WithValues("node", node.Name, "service", serviceName)
	log.Info("would restart service on node")
	
	// 示例实现：创建一个 Job 来在节点上执行重启命令
	// 实际实现需要创建 Pod 或使用其他方式在节点上执行命令
	
	return nil
}

// drainNode 驱逐节点
func (r *NodeHealingReconciler) drainNode(ctx context.Context, node *corev1.Node) error {
	// 这里应该实现节点驱逐逻辑
	// 可以使用 kubectl drain 命令的逻辑
	
	log := r.Log.WithValues("node", node.Name)
	log.Info("would drain node")
	
	// 实际实现需要：
	// 1. 标记节点为不可调度
	// 2. 驱逐节点上的 Pod
	// 3. 等待 Pod 迁移完成
	
	return nil
}

// executeScriptOnNode 在节点上执行脚本
func (r *NodeHealingReconciler) executeScriptOnNode(ctx context.Context, node *corev1.Node, script, scriptType string) error {
	// 这里应该实现脚本执行逻辑
	// 可以通过创建 Pod 或使用其他方式执行
	
	log := r.Log.WithValues("node", node.Name, "scriptType", scriptType)
	log.Info("would execute script on node", "script", script)
	
	// 实际实现需要创建 Pod 或使用 DaemonSet 执行脚本
	
	return nil
}

// recordEvent 记录事件
func (r *NodeHealingReconciler) recordEvent(node *corev1.Node, reason, message, eventType string) {
	// 这里应该记录 Kubernetes 事件
	// 简化实现
	r.Log.Info("recording event", "node", node.Name, "reason", reason, "message", message, "type", eventType)
}

// SetupWithManager sets up the controller with the Manager.
func (r *NodeHealingReconciler) SetupWithManager(mgr ctrl.Manager) error {
	r.Log = mgr.GetLogger().WithName("nodehealing-controller")

	// 创建谓词，只处理节点状态变化
	nodePredicate := predicate.Funcs{
		CreateFunc: func(e event.CreateEvent) bool {
			return true // 处理新创建的节点
		},
		UpdateFunc: func(e event.UpdateEvent) bool {
			oldNode := e.ObjectOld.(*corev1.Node)
			newNode := e.ObjectNew.(*corev1.Node)
			
			// 只处理状态变化的更新
			return r.hasStatusChanged(oldNode, newNode)
		},
		DeleteFunc: func(e event.DeleteEvent) bool {
			return false // 不处理删除事件
		},
		GenericFunc: func(e event.GenericEvent) bool {
			return false // 不处理通用事件
		},
	}

	return ctrl.NewControllerManagedBy(mgr).
		For(&corev1.Node{}).
		WithEventFilter(nodePredicate).
		Complete(r)
}

// hasStatusChanged 检查节点状态是否发生变化
func (r *NodeHealingReconciler) hasStatusChanged(oldNode, newNode *corev1.Node) bool {
	// 检查条件状态变化
	oldConditions := make(map[corev1.NodeConditionType]corev1.ConditionStatus)
	newConditions := make(map[corev1.NodeConditionType]corev1.ConditionStatus)

	for _, condition := range oldNode.Status.Conditions {
		oldConditions[condition.Type] = condition.Status
	}

	for _, condition := range newNode.Status.Conditions {
		newConditions[condition.Type] = condition.Status
	}

	// 比较关键条件
	importantConditions := []corev1.NodeConditionType{
		corev1.NodeReady,
		corev1.NodeMemoryPressure,
		corev1.NodeDiskPressure,
		corev1.NodePIDPressure,
	}

	for _, conditionType := range importantConditions {
		if oldConditions[conditionType] != newConditions[conditionType] {
			return true
		}
	}

	return false
}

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

package detection

import (
	"context"
	"strings"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"

	selfhealingv1alpha1 "github.com/pwxwmm/k8s_operator_sre/api/v1alpha1"
)

// Detector 检测器接口
type Detector interface {
	DetectPodCondition(ctx context.Context, pod client.Object, condition selfhealingv1alpha1.DetectionCondition) (bool, error)
	DetectNodeCondition(ctx context.Context, node client.Object, condition selfhealingv1alpha1.DetectionCondition) (bool, error)
}

// detector 检测器实现
type detector struct {
	client client.Client
	logger logr.Logger
}

// NewDetector 创建新的检测器
func NewDetector(client client.Client, logger logr.Logger) Detector {
	return &detector{
		client: client,
		logger: logger,
	}
}

// DetectPodCondition 检测 Pod 条件
func (d *detector) DetectPodCondition(ctx context.Context, pod client.Object, condition selfhealingv1alpha1.DetectionCondition) (bool, error) {
	switch condition.Type {
	case "PodStatus":
		return d.detectPodStatus(ctx, pod, condition.Status)
	case "LogKeyword":
		return d.detectPodLogKeywords(ctx, pod, condition.LogKeywords)
	case "MetricThreshold":
		return d.detectPodMetricThreshold(ctx, pod, condition.MetricThreshold)
	default:
		d.logger.Info("unsupported detection condition type", "type", condition.Type)
		return false, nil
	}
}

// DetectNodeCondition 检测节点条件
func (d *detector) DetectNodeCondition(ctx context.Context, node client.Object, condition selfhealingv1alpha1.DetectionCondition) (bool, error) {
	switch condition.Type {
	case "NodeStatus":
		return d.detectNodeStatus(ctx, node, condition.Status)
	case "LogKeyword":
		return d.detectNodeLogKeywords(ctx, node, condition.LogKeywords)
	case "MetricThreshold":
		return d.detectNodeMetricThreshold(ctx, node, condition.MetricThreshold)
	default:
		d.logger.Info("unsupported detection condition type", "type", condition.Type)
		return false, nil
	}
}

// detectPodStatus 检测 Pod 状态
func (d *detector) detectPodStatus(ctx context.Context, pod client.Object, expectedStatus string) (bool, error) {
	// 获取最新的 Pod 信息
	var latestPod corev1.Pod
	if err := d.client.Get(ctx, types.NamespacedName{
		Name:      pod.GetName(),
		Namespace: pod.GetNamespace(),
	}, &latestPod); err != nil {
		return false, err
	}

	actualStatus := d.getPodStatus(&latestPod)
	
	d.logger.Info("detecting pod status", 
		"pod", latestPod.Name, 
		"expected", expectedStatus, 
		"actual", actualStatus)

	return actualStatus == expectedStatus, nil
}

// getPodStatus 获取 Pod 状态
func (d *detector) getPodStatus(pod *corev1.Pod) string {
	switch pod.Status.Phase {
	case corev1.PodPending:
		// 检查是否有容器镜像拉取问题
		for _, containerStatus := range pod.Status.ContainerStatuses {
			if containerStatus.State.Waiting != nil {
				reason := containerStatus.State.Waiting.Reason
				if reason == "ImagePullBackOff" || reason == "ErrImagePull" {
					return "ImagePullFailed"
				}
			}
		}
		return "Pending"
	case corev1.PodRunning:
		// 检查容器重启情况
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

// detectPodLogKeywords 检测 Pod 日志关键字
func (d *detector) detectPodLogKeywords(ctx context.Context, pod client.Object, keywords []string) (bool, error) {
	// 这里应该实现读取 Pod 日志的逻辑
	// 简化实现，实际需要调用 Kubernetes API 获取日志
	
	d.logger.Info("detecting pod log keywords", 
		"pod", pod.GetName(), 
		"keywords", keywords)

	// 示例实现：检查 Pod 事件中的关键字
	var latestPod corev1.Pod
	if err := d.client.Get(ctx, types.NamespacedName{
		Name:      pod.GetName(),
		Namespace: pod.GetNamespace(),
	}, &latestPod); err != nil {
		return false, err
	}

	// 检查容器状态消息
	for _, containerStatus := range latestPod.Status.ContainerStatuses {
		if containerStatus.State.Waiting != nil {
			message := containerStatus.State.Waiting.Message
			for _, keyword := range keywords {
				if strings.Contains(strings.ToLower(message), strings.ToLower(keyword)) {
					return true, nil
				}
			}
		}
		if containerStatus.State.Terminated != nil {
			message := containerStatus.State.Terminated.Message
			for _, keyword := range keywords {
				if strings.Contains(strings.ToLower(message), strings.ToLower(keyword)) {
					return true, nil
				}
			}
		}
	}

	return false, nil
}

// detectPodMetricThreshold 检测 Pod 指标阈值
func (d *detector) detectPodMetricThreshold(ctx context.Context, pod client.Object, threshold selfhealingv1alpha1.MetricThreshold) (bool, error) {
	// 这里应该实现从 Prometheus 或其他监控系统获取指标的逻辑
	// 简化实现
	
	d.logger.Info("detecting pod metric threshold", 
		"pod", pod.GetName(), 
		"metric", threshold.Metric,
		"threshold", threshold.Threshold,
		"operator", threshold.Operator)

	// 实际实现需要：
	// 1. 连接到 Prometheus
	// 2. 查询指标值
	// 3. 比较阈值

	return false, nil
}

// detectNodeStatus 检测节点状态
func (d *detector) detectNodeStatus(ctx context.Context, node client.Object, expectedStatus string) (bool, error) {
	// 获取最新的节点信息
	var latestNode corev1.Node
	if err := d.client.Get(ctx, types.NamespacedName{
		Name: node.GetName(),
	}, &latestNode); err != nil {
		return false, err
	}

	actualStatus := d.getNodeStatus(&latestNode)
	
	d.logger.Info("detecting node status", 
		"node", latestNode.Name, 
		"expected", expectedStatus, 
		"actual", actualStatus)

	return actualStatus == expectedStatus, nil
}

// getNodeStatus 获取节点状态
func (d *detector) getNodeStatus(node *corev1.Node) string {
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

	// 检查节点是否可调度
	if node.Spec.Unschedulable {
		return "Unschedulable"
	}

	return "Ready"
}

// detectNodeLogKeywords 检测节点日志关键字
func (d *detector) detectNodeLogKeywords(ctx context.Context, node client.Object, keywords []string) (bool, error) {
	// 这里应该实现读取节点日志的逻辑
	// 简化实现，检查节点事件
	
	d.logger.Info("detecting node log keywords", 
		"node", node.GetName(), 
		"keywords", keywords)

	var latestNode corev1.Node
	if err := d.client.Get(ctx, types.NamespacedName{
		Name: node.GetName(),
	}, &latestNode); err != nil {
		return false, err
	}

	// 检查节点条件消息
	for _, condition := range latestNode.Status.Conditions {
		message := condition.Message
		for _, keyword := range keywords {
			if strings.Contains(strings.ToLower(message), strings.ToLower(keyword)) {
				return true, nil
			}
		}
	}

	return false, nil
}

// detectNodeMetricThreshold 检测节点指标阈值
func (d *detector) detectNodeMetricThreshold(ctx context.Context, node client.Object, threshold selfhealingv1alpha1.MetricThreshold) (bool, error) {
	// 这里应该实现从监控系统获取节点指标的逻辑
	// 简化实现
	
	d.logger.Info("detecting node metric threshold", 
		"node", node.GetName(), 
		"metric", threshold.Metric,
		"threshold", threshold.Threshold,
		"operator", threshold.Operator)

	// 实际实现需要：
	// 1. 连接到监控系统
	// 2. 查询节点指标值
	// 3. 比较阈值

	return false, nil
}

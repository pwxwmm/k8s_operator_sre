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

package healing

import (
	"context"
	"fmt"
	"time"

	"github.com/go-logr/logr"
	corev1 "k8s.io/api/core/v1"
	batchv1 "k8s.io/api/batch/v1"
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
	"k8s.io/apimachinery/pkg/runtime"
	"k8s.io/apimachinery/pkg/types"
	"sigs.k8s.io/controller-runtime/pkg/client"
	"sigs.k8s.io/controller-runtime/pkg/controller/controllerutil"

	selfhealingv1alpha1 "github.com/pwxwmm/k8s_operator_sre/api/v1alpha1"
)

// Healer 修复器接口
type Healer interface {
	ExecutePodAction(ctx context.Context, pod client.Object, action selfhealingv1alpha1.HealingAction) error
	ExecuteNodeAction(ctx context.Context, node client.Object, action selfhealingv1alpha1.HealingAction) error
}

// healer 修复器实现
type healer struct {
	client client.Client
	logger logr.Logger
	scheme *runtime.Scheme
}

// NewHealer 创建新的修复器
func NewHealer(client client.Client, logger logr.Logger) Healer {
	return &healer{
		client: client,
		logger: logger,
	}
}

// SetScheme 设置 scheme
func (h *healer) SetScheme(scheme *runtime.Scheme) {
	h.scheme = scheme
}

// ExecutePodAction 执行 Pod 修复动作
func (h *healer) ExecutePodAction(ctx context.Context, pod client.Object, action selfhealingv1alpha1.HealingAction) error {
	h.logger.Info("executing pod healing action", 
		"pod", pod.GetName(), 
		"action", action.Type)

	switch action.Type {
	case "DeletePod":
		return h.deletePod(ctx, pod)
	case "RestartPod":
		return h.restartPod(ctx, pod)
	case "ScaleUp":
		return h.scaleUpPod(ctx, pod, action)
	default:
		return fmt.Errorf("unsupported pod action type: %s", action.Type)
	}
}

// ExecuteNodeAction 执行节点修复动作
func (h *healer) ExecuteNodeAction(ctx context.Context, node client.Object, action selfhealingv1alpha1.HealingAction) error {
	h.logger.Info("executing node healing action", 
		"node", node.GetName(), 
		"action", action.Type)

	switch action.Type {
	case "RestartService":
		return h.restartServiceOnNode(ctx, node, action.ServiceName)
	case "DrainNode":
		return h.drainNode(ctx, node)
	case "ExecuteScript":
		return h.executeScriptOnNode(ctx, node, action.Script, action.ScriptType)
	default:
		return fmt.Errorf("unsupported node action type: %s", action.Type)
	}
}

// deletePod 删除 Pod
func (h *healer) deletePod(ctx context.Context, pod client.Object) error {
	h.logger.Info("deleting pod", "pod", pod.GetName(), "namespace", pod.GetNamespace())
	
	// 删除 Pod，Kubernetes 会自动重新创建（如果是 DaemonSet 或 Deployment 管理的）
	return h.client.Delete(ctx, pod)
}

// restartPod 重启 Pod
func (h *healer) restartPod(ctx context.Context, pod client.Object) error {
	h.logger.Info("restarting pod", "pod", pod.GetName(), "namespace", pod.GetNamespace())
	
	// 删除 Pod 来触发重启
	return h.deletePod(ctx, pod)
}

// scaleUpPod 扩容 Pod（通过扩容 Deployment）
func (h *healer) scaleUpPod(ctx context.Context, pod client.Object, action selfhealingv1alpha1.HealingAction) error {
	h.logger.Info("scaling up pod", "pod", pod.GetName(), "namespace", pod.GetNamespace())
	
	// 这里应该实现扩容逻辑
	// 简化实现，实际需要找到对应的 Deployment 或 ReplicaSet 并扩容
	
	return nil
}

// restartServiceOnNode 在节点上重启服务
func (h *healer) restartServiceOnNode(ctx context.Context, node client.Object, serviceName string) error {
	h.logger.Info("restarting service on node", 
		"node", node.GetName(), 
		"service", serviceName)

	// 创建一个 Job 来在指定节点上执行重启命令
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("restart-service-%s-%d", serviceName, time.Now().Unix()),
			Namespace: "kube-system", // 使用系统命名空间
		},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					NodeName: node.GetName(),
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{
						{
							Name:    "restart-service",
							Image:   "alpine:latest",
							Command: []string{"sh", "-c"},
							Args: []string{
								fmt.Sprintf("apk add --no-cache curl && curl -X POST -H 'Content-Type: application/json' -d '{\"command\":\"systemctl restart %s\"}' http://localhost:8080/api/v1/execute", serviceName),
							},
							SecurityContext: &corev1.SecurityContext{
								Privileged: &[]bool{true}[0],
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "host-root",
									MountPath: "/host",
									ReadOnly:  false,
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "host-root",
							VolumeSource: corev1.VolumeSource{
								HostPath: &corev1.HostPathVolumeSource{
									Path: "/",
								},
							},
						},
					},
					HostNetwork: true,
					HostPID:     true,
				},
			},
		},
	}

	// 设置清理策略
	job.Spec.TTLSecondsAfterFinished = &[]int32{300}[0] // 5分钟后清理

	return h.client.Create(ctx, job)
}

// drainNode 驱逐节点
func (h *healer) drainNode(ctx context.Context, node client.Object) error {
	h.logger.Info("draining node", "node", node.GetName())

	// 1. 标记节点为不可调度
	nodeCopy := node.DeepCopyObject().(client.Object)
	if err := h.client.Get(ctx, types.NamespacedName{Name: node.GetName()}, nodeCopy); err != nil {
		return err
	}

	// 这里需要将节点标记为不可调度
	// 实际实现需要修改节点的 Spec.Unschedulable 字段

	// 2. 驱逐节点上的 Pod
	// 这里应该实现 Pod 驱逐逻辑

	return nil
}

// executeScriptOnNode 在节点上执行脚本
func (h *healer) executeScriptOnNode(ctx context.Context, node client.Object, script, scriptType string) error {
	h.logger.Info("executing script on node", 
		"node", node.GetName(), 
		"scriptType", scriptType)

	// 根据脚本类型选择不同的执行方式
	switch scriptType {
	case "shell":
		return h.executeShellScriptOnNode(ctx, node, script)
	case "python":
		return h.executePythonScriptOnNode(ctx, node, script)
	case "ansible":
		return h.executeAnsiblePlaybookOnNode(ctx, node, script)
	default:
		return fmt.Errorf("unsupported script type: %s", scriptType)
	}
}

// executeShellScriptOnNode 在节点上执行 Shell 脚本
func (h *healer) executeShellScriptOnNode(ctx context.Context, node client.Object, script string) error {
	// 创建一个 Job 来在指定节点上执行脚本
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("execute-script-%d", time.Now().Unix()),
			Namespace: "kube-system",
		},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					NodeName: node.GetName(),
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{
						{
							Name:    "script-executor",
							Image:   "alpine:latest",
							Command: []string{"sh", "-c"},
							Args:    []string{script},
							SecurityContext: &corev1.SecurityContext{
								Privileged: &[]bool{true}[0],
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "host-root",
									MountPath: "/host",
									ReadOnly:  false,
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "host-root",
							VolumeSource: corev1.VolumeSource{
								HostPath: &corev1.HostPathVolumeSource{
									Path: "/",
								},
							},
						},
					},
					HostNetwork: true,
					HostPID:     true,
				},
			},
		},
	}

	// 设置清理策略
	job.Spec.TTLSecondsAfterFinished = &[]int32{300}[0]

	return h.client.Create(ctx, job)
}

// executePythonScriptOnNode 在节点上执行 Python 脚本
func (h *healer) executePythonScriptOnNode(ctx context.Context, node client.Object, script string) error {
	// 创建包含 Python 环境的 Job
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("execute-python-script-%d", time.Now().Unix()),
			Namespace: "kube-system",
		},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					NodeName: node.GetName(),
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{
						{
							Name:    "python-executor",
							Image:   "python:3.9-alpine",
							Command: []string{"python3", "-c"},
							Args:    []string{script},
							SecurityContext: &corev1.SecurityContext{
								Privileged: &[]bool{true}[0],
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "host-root",
									MountPath: "/host",
									ReadOnly:  false,
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "host-root",
							VolumeSource: corev1.VolumeSource{
								HostPath: &corev1.HostPathVolumeSource{
									Path: "/",
								},
							},
						},
					},
					HostNetwork: true,
					HostPID:     true,
				},
			},
		},
	}

	job.Spec.TTLSecondsAfterFinished = &[]int32{300}[0]

	return h.client.Create(ctx, job)
}

// executeAnsiblePlaybookOnNode 在节点上执行 Ansible Playbook
func (h *healer) executeAnsiblePlaybookOnNode(ctx context.Context, node client.Object, playbook string) error {
	// 创建包含 Ansible 的 Job
	job := &batchv1.Job{
		ObjectMeta: metav1.ObjectMeta{
			Name:      fmt.Sprintf("execute-ansible-playbook-%d", time.Now().Unix()),
			Namespace: "kube-system",
		},
		Spec: batchv1.JobSpec{
			Template: corev1.PodTemplateSpec{
				Spec: corev1.PodSpec{
					NodeName: node.GetName(),
					RestartPolicy: corev1.RestartPolicyNever,
					Containers: []corev1.Container{
						{
							Name:    "ansible-executor",
							Image:   "ansible/ansible-runner:latest",
							Command: []string{"ansible-playbook"},
							Args:    []string{"-i", "localhost,", "--connection=local", "-"},
							SecurityContext: &corev1.SecurityContext{
								Privileged: &[]bool{true}[0],
							},
							VolumeMounts: []corev1.VolumeMount{
								{
									Name:      "host-root",
									MountPath: "/host",
									ReadOnly:  false,
								},
							},
						},
					},
					Volumes: []corev1.Volume{
						{
							Name: "host-root",
							VolumeSource: corev1.VolumeSource{
								HostPath: &corev1.HostPathVolumeSource{
									Path: "/",
								},
							},
						},
					},
					HostNetwork: true,
					HostPID:     true,
				},
			},
		},
	}

	job.Spec.TTLSecondsAfterFinished = &[]int32{300}[0]

	return h.client.Create(ctx, job)
}

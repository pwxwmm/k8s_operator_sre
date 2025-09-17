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

package v1alpha1

import (
	metav1 "k8s.io/apimachinery/pkg/apis/meta/v1"
)

// SelfHealingPolicySpec defines the desired state of SelfHealingPolicy
type SelfHealingPolicySpec struct {
	// 作者信息
	// +optional
	Author AuthorInfo `json:"author,omitempty"`

	// 目标类型：Pod 或 Node
	// +kubebuilder:validation:Enum=Pod;Node
	TargetType string `json:"targetType"`

	// 目标选择器
	// +optional
	TargetSelector TargetSelector `json:"targetSelector,omitempty"`

	// 修复规则列表
	Rules []SelfHealingRule `json:"rules"`

	// 是否启用此策略
	// +kubebuilder:default=true
	Enabled bool `json:"enabled,omitempty"`

	// 策略优先级，数字越小优先级越高
	// +kubebuilder:default=100
	Priority int32 `json:"priority,omitempty"`
}

// AuthorInfo 作者信息
type AuthorInfo struct {
	// 作者姓名
	// +kubebuilder:default="mmwei3"
	Name string `json:"name,omitempty"`

	// 邮箱列表
	// +optional
	Emails []string `json:"emails,omitempty"`

	// 创建日期
	// +optional
	CreatedAt string `json:"createdAt,omitempty"`
}

// TargetSelector 目标选择器
type TargetSelector struct {
	// 标签选择器
	// +optional
	MatchLabels map[string]string `json:"matchLabels,omitempty"`

	// 表达式选择器
	// +optional
	MatchExpressions []metav1.LabelSelectorRequirement `json:"matchExpressions,omitempty"`

	// 命名空间
	// +optional
	Namespaces []string `json:"namespaces,omitempty"`

	// 节点选择器
	// +optional
	NodeSelector map[string]string `json:"nodeSelector,omitempty"`
}

// SelfHealingRule 修复规则
type SelfHealingRule struct {
	// 规则名称
	Name string `json:"name"`

	// 规则描述
	// +optional
	Description string `json:"description,omitempty"`

	// 检测条件
	Condition DetectionCondition `json:"condition"`

	// 修复动作
	Action HealingAction `json:"action"`

	// 规则优先级
	// +kubebuilder:default=100
	Priority int32 `json:"priority,omitempty"`

	// 是否启用此规则
	// +kubebuilder:default=true
	Enabled bool `json:"enabled,omitempty"`
}

// DetectionCondition 检测条件
type DetectionCondition struct {
	// 条件类型
	// +kubebuilder:validation:Enum=PodStatus;NodeStatus;LogKeyword;MetricThreshold;Custom
	Type string `json:"type"`

	// 状态条件（用于 PodStatus 和 NodeStatus）
	// +optional
	Status string `json:"status,omitempty"`

	// 日志关键字（用于 LogKeyword）
	// +optional
	LogKeywords []string `json:"logKeywords,omitempty"`

	// 指标阈值（用于 MetricThreshold）
	// +optional
	MetricThreshold MetricThreshold `json:"metricThreshold,omitempty"`

	// 自定义条件（用于 Custom）
	// +optional
	CustomCondition CustomCondition `json:"customCondition,omitempty"`

	// 检测间隔时间（秒）
	// +kubebuilder:default=30
	CheckInterval int32 `json:"checkInterval,omitempty"`

	// 连续失败次数才触发修复
	// +kubebuilder:default=1
	FailureThreshold int32 `json:"failureThreshold,omitempty"`
}

// MetricThreshold 指标阈值
type MetricThreshold struct {
	// 指标名称
	Metric string `json:"metric"`

	// 阈值
	Threshold float64 `json:"threshold"`

	// 比较操作符
	// +kubebuilder:validation:Enum=gt;lt;eq;gte;lte
	Operator string `json:"operator"`

	// 指标来源
	// +kubebuilder:validation:Enum=Prometheus;Custom
	Source string `json:"source"`
}

// CustomCondition 自定义条件
type CustomCondition struct {
	// 脚本路径或内容
	Script string `json:"script"`

	// 脚本类型
	// +kubebuilder:validation:Enum=shell;python;go
	Type string `json:"type"`

	// 超时时间（秒）
	// +kubebuilder:default=60
	Timeout int32 `json:"timeout,omitempty"`
}

// HealingAction 修复动作
type HealingAction struct {
	// 动作类型
	// +kubebuilder:validation:Enum=DeletePod;RestartService;DrainNode;ExecuteScript;ScaleUp;ScaleDown
	Type string `json:"type"`

	// 最大重试次数
	// +kubebuilder:default=3
	MaxRetries int32 `json:"maxRetries,omitempty"`

	// 重试间隔（秒）
	// +kubebuilder:default=30
	RetryInterval int32 `json:"retryInterval,omitempty"`

	// 服务名称（用于 RestartService）
	// +optional
	ServiceName string `json:"serviceName,omitempty"`

	// 脚本内容（用于 ExecuteScript）
	// +optional
	Script string `json:"script,omitempty"`

	// 脚本类型
	// +optional
	// +kubebuilder:validation:Enum=shell;python;ansible
	ScriptType string `json:"scriptType,omitempty"`

	// 是否需要人工确认
	// +kubebuilder:default=false
	RequireApproval bool `json:"requireApproval,omitempty"`

	// 修复后等待时间（秒）
	// +kubebuilder:default=60
	WaitAfterAction int32 `json:"waitAfterAction,omitempty"`
}

// SelfHealingPolicyStatus defines the observed state of SelfHealingPolicy
type SelfHealingPolicyStatus struct {
	// 策略状态
	// +kubebuilder:validation:Enum=Active;Inactive;Error
	Status string `json:"status,omitempty"`

	// 最后更新时间
	LastUpdated metav1.Time `json:"lastUpdated,omitempty"`

	// 修复统计
	HealingStats HealingStats `json:"healingStats,omitempty"`

	// 当前活跃的修复操作
	ActiveHealings []ActiveHealing `json:"activeHealings,omitempty"`

	// 错误信息
	ErrorMessage string `json:"errorMessage,omitempty"`
}

// HealingStats 修复统计
type HealingStats struct {
	// 总修复次数
	TotalHealings int32 `json:"totalHealings,omitempty"`

	// 成功修复次数
	SuccessfulHealings int32 `json:"successfulHealings,omitempty"`

	// 失败修复次数
	FailedHealings int32 `json:"failedHealings,omitempty"`

	// 最后修复时间
	LastHealingTime metav1.Time `json:"lastHealingTime,omitempty"`
}

// ActiveHealing 当前活跃的修复操作
type ActiveHealing struct {
	// 修复 ID
	ID string `json:"id"`

	// 目标资源
	Target string `json:"target"`

	// 规则名称
	RuleName string `json:"ruleName"`

	// 动作类型
	ActionType string `json:"actionType"`

	// 开始时间
	StartTime metav1.Time `json:"startTime"`

	// 重试次数
	RetryCount int32 `json:"retryCount"`

	// 状态
	// +kubebuilder:validation:Enum=Running;Success;Failed;PendingApproval
	Status string `json:"status"`
}

// +kubebuilder:object:root=true
// +kubebuilder:subresource:status
// +kubebuilder:resource:scope=Namespaced,shortName=shp
// +kubebuilder:printcolumn:name="Target Type",type="string",JSONPath=".spec.targetType"
// +kubebuilder:printcolumn:name="Status",type="string",JSONPath=".status.status"
// +kubebuilder:printcolumn:name="Total Healings",type="integer",JSONPath=".status.healingStats.totalHealings"
// +kubebuilder:printcolumn:name="Last Updated",type="date",JSONPath=".status.lastUpdated"

// SelfHealingPolicy is the Schema for the selfhealingpolicies API
type SelfHealingPolicy struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	Spec   SelfHealingPolicySpec   `json:"spec,omitempty"`
	Status SelfHealingPolicyStatus `json:"status,omitempty"`
}

// +kubebuilder:object:root=true

// SelfHealingPolicyList contains a list of SelfHealingPolicy
type SelfHealingPolicyList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SelfHealingPolicy `json:"items"`
}

// SelfHealingEvent 修复事件
type SelfHealingEvent struct {
	metav1.TypeMeta   `json:",inline"`
	metav1.ObjectMeta `json:"metadata,omitempty"`

	// 事件类型
	// +kubebuilder:validation:Enum=Detection;Action;Result
	EventType string `json:"eventType"`

	// 目标资源
	Target string `json:"target"`

	// 策略名称
	PolicyName string `json:"policyName"`

	// 规则名称
	RuleName string `json:"ruleName"`

	// 事件详情
	Details map[string]string `json:"details,omitempty"`

	// 时间戳
	Timestamp metav1.Time `json:"timestamp"`

	// 作者信息
	Author AuthorInfo `json:"author"`
}

// +kubebuilder:object:root=true

// SelfHealingEventList contains a list of SelfHealingEvent
type SelfHealingEventList struct {
	metav1.TypeMeta `json:",inline"`
	metav1.ListMeta `json:"metadata,omitempty"`
	Items           []SelfHealingEvent `json:"items"`
}

func init() {
	SchemeBuilder.Register(&SelfHealingPolicy{}, &SelfHealingPolicyList{})
	SchemeBuilder.Register(&SelfHealingEvent{}, &SelfHealingEventList{})
}

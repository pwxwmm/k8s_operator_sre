# Self-Healing Operator 使用指南

## 作者信息

**姓名**: mmwei3  
**邮箱**: 
- 1300042631@qq.com
- mmwei3@iflytek.com

**项目信息**:
- 创建日期: 2025年08月22日
- 天气: 多云
- 时间: 下午

## 概述

Self-Healing Operator 提供了灵活的配置方式来定义自动化故障修复策略。本指南将详细介绍如何配置和使用各种修复策略。

## 核心概念

### SelfHealingPolicy
修复策略的核心资源，定义了：
- 监控目标（Pod 或 Node）
- 检测条件
- 修复动作
- 执行参数

### 检测条件类型
- **PodStatus**: 检测 Pod 状态
- **NodeStatus**: 检测节点状态
- **LogKeyword**: 检测日志关键字
- **MetricThreshold**: 检测指标阈值
- **Custom**: 自定义检测脚本

### 修复动作类型
- **DeletePod**: 删除 Pod
- **RestartService**: 重启服务
- **DrainNode**: 驱逐节点
- **ExecuteScript**: 执行脚本
- **ScaleUp/ScaleDown**: 扩缩容

## 配置示例

### 1. Pod 修复策略

#### 基本 Pod 修复策略

```yaml
apiVersion: selfhealing.mmwei3.io/v1alpha1
kind: SelfHealingPolicy
metadata:
  name: basic-pod-healing
  namespace: default
spec:
  author:
    name: "mmwei3"
    emails:
      - "1300042631@qq.com"
    createdAt: "2025年08月22日"
  
  targetType: "Pod"
  enabled: true
  priority: 100
  
  targetSelector:
    namespaces: ["default", "production"]
    matchLabels:
      app: "my-app"
  
  rules:
  - name: "pod-failed"
    description: "修复失败的 Pod"
    enabled: true
    priority: 10
    condition:
      type: "PodStatus"
      status: "Failed"
      checkInterval: 60
      failureThreshold: 1
    action:
      type: "DeletePod"
      maxRetries: 3
      retryInterval: 60
      waitAfterAction: 120
      requireApproval: false
```

#### DaemonSet Pod 修复策略

```yaml
apiVersion: selfhealing.mmwei3.io/v1alpha1
kind: SelfHealingPolicy
metadata:
  name: daemonset-healing
  namespace: kube-system
spec:
  author:
    name: "mmwei3"
    emails:
      - "1300042631@qq.com"
    createdAt: "2025年08月22日"
  
  targetType: "Pod"
  enabled: true
  priority: 50
  
  targetSelector:
    namespaces: ["kube-system", "monitoring"]
    matchLabels:
      app: "node-exporter"
  
  rules:
  - name: "node-exporter-not-running"
    description: "修复 node-exporter Pod 异常"
    enabled: true
    priority: 10
    condition:
      type: "PodStatus"
      status: "NotRunning"
      checkInterval: 30
      failureThreshold: 1
    action:
      type: "DeletePod"
      maxRetries: 3
      retryInterval: 30
      waitAfterAction: 60
      requireApproval: false
```

### 2. 节点修复策略

#### 基本节点修复策略

```yaml
apiVersion: selfhealing.mmwei3.io/v1alpha1
kind: SelfHealingPolicy
metadata:
  name: basic-node-healing
  namespace: kube-system
spec:
  author:
    name: "mmwei3"
    emails:
      - "1300042631@qq.com"
    createdAt: "2025年08月22日"
  
  targetType: "Node"
  enabled: true
  priority: 10
  
  targetSelector:
    nodeSelector:
      node-role.kubernetes.io/worker: ""
  
  rules:
  - name: "node-notready"
    description: "修复 NotReady 节点"
    enabled: true
    priority: 10
    condition:
      type: "NodeStatus"
      status: "NotReady"
      checkInterval: 60
      failureThreshold: 2
    action:
      type: "RestartService"
      serviceName: "kubelet"
      maxRetries: 3
      retryInterval: 120
      waitAfterAction: 180
      requireApproval: false
```

#### 高级节点修复策略

```yaml
apiVersion: selfhealing.mmwei3.io/v1alpha1
kind: SelfHealingPolicy
metadata:
  name: advanced-node-healing
  namespace: kube-system
spec:
  author:
    name: "mmwei3"
    emails:
      - "1300042631@qq.com"
    createdAt: "2025年08月22日"
  
  targetType: "Node"
  enabled: true
  priority: 20
  
  targetSelector:
    nodeSelector:
      node-role.kubernetes.io/worker: ""
  
  rules:
  - name: "container-runtime-error"
    description: "修复容器运行时错误"
    enabled: true
    priority: 20
    condition:
      type: "LogKeyword"
      logKeywords:
        - "containerd: error"
        - "docker: error"
        - "runtime error"
      checkInterval: 240
      failureThreshold: 3
    action:
      type: "ExecuteScript"
      script: |
        #!/bin/bash
        echo "Restarting container runtime services"
        
        # 检测并重启容器运行时
        if systemctl is-active --quiet containerd; then
          systemctl restart containerd
          sleep 10
        fi
        
        if systemctl is-active --quiet docker; then
          systemctl restart docker
          sleep 10
        fi
        
        # 重启 kubelet
        systemctl restart kubelet
        echo "Container runtime restart completed"
      scriptType: "shell"
      maxRetries: 2
      retryInterval: 300
      waitAfterAction: 180
      requireApproval: false
```

### 3. 指标阈值检测策略

```yaml
apiVersion: selfhealing.mmwei3.io/v1alpha1
kind: SelfHealingPolicy
metadata:
  name: metric-threshold-healing
  namespace: monitoring
spec:
  author:
    name: "mmwei3"
    emails:
      - "1300042631@qq.com"
    createdAt: "2025年08月22日"
  
  targetType: "Pod"
  enabled: true
  priority: 30
  
  targetSelector:
    matchLabels:
      app: "my-app"
  
  rules:
  - name: "high-memory-usage"
    description: "检测高内存使用率"
    enabled: true
    priority: 10
    condition:
      type: "MetricThreshold"
      metricThreshold:
        metric: "container_memory_usage_bytes"
        threshold: 1073741824  # 1GB
        operator: "gt"
        source: "Prometheus"
      checkInterval: 60
      failureThreshold: 3
    action:
      type: "DeletePod"
      maxRetries: 2
      retryInterval: 120
      waitAfterAction: 60
      requireApproval: false
```

## 高级配置

### 1. 自定义检测脚本

```yaml
apiVersion: selfhealing.mmwei3.io/v1alpha1
kind: SelfHealingPolicy
metadata:
  name: custom-detection-healing
  namespace: default
spec:
  author:
    name: "mmwei3"
    emails:
      - "1300042631@qq.com"
    createdAt: "2025年08月22日"
  
  targetType: "Pod"
  enabled: true
  priority: 40
  
  targetSelector:
    matchLabels:
      app: "my-app"
  
  rules:
  - name: "custom-health-check"
    description: "自定义健康检查"
    enabled: true
    priority: 10
    condition:
      type: "Custom"
      customCondition:
        script: |
          #!/bin/bash
          # 自定义健康检查脚本
          if curl -f http://localhost:8080/health; then
            exit 0
          else
            exit 1
          fi
        type: "shell"
        timeout: 30
      checkInterval: 30
      failureThreshold: 2
    action:
      type: "DeletePod"
      maxRetries: 3
      retryInterval: 60
      waitAfterAction: 90
      requireApproval: false
```

### 2. 多规则策略

```yaml
apiVersion: selfhealing.mmwei3.io/v1alpha1
kind: SelfHealingPolicy
metadata:
  name: multi-rule-healing
  namespace: default
spec:
  author:
    name: "mmwei3"
    emails:
      - "1300042631@qq.com"
    createdAt: "2025年08月22日"
  
  targetType: "Pod"
  enabled: true
  priority: 50
  
  targetSelector:
    matchLabels:
      app: "my-app"
  
  rules:
  # 规则1: Pod 失败
  - name: "pod-failed"
    description: "修复失败的 Pod"
    enabled: true
    priority: 10
    condition:
      type: "PodStatus"
      status: "Failed"
      checkInterval: 60
      failureThreshold: 1
    action:
      type: "DeletePod"
      maxRetries: 3
      retryInterval: 60
      waitAfterAction: 120
      requireApproval: false
  
  # 规则2: Pod 重启循环
  - name: "pod-restart-loop"
    description: "修复重启循环的 Pod"
    enabled: true
    priority: 20
    condition:
      type: "PodStatus"
      status: "Restarting"
      checkInterval: 120
      failureThreshold: 3
    action:
      type: "DeletePod"
      maxRetries: 2
      retryInterval: 120
      waitAfterAction: 180
      requireApproval: false
  
  # 规则3: 镜像拉取失败
  - name: "image-pull-failed"
    description: "修复镜像拉取失败的 Pod"
    enabled: true
    priority: 5
    condition:
      type: "PodStatus"
      status: "ImagePullFailed"
      checkInterval: 30
      failureThreshold: 1
    action:
      type: "DeletePod"
      maxRetries: 5
      retryInterval: 60
      waitAfterAction: 90
      requireApproval: false
```

## 最佳实践

### 1. 策略设计原则

1. **优先级设置**: 数字越小优先级越高
2. **检测间隔**: 根据业务重要性设置合适的检测间隔
3. **失败阈值**: 避免误报，设置合理的失败阈值
4. **重试策略**: 设置合理的重试次数和间隔

### 2. 安全考虑

1. **危险操作**: 设置 `requireApproval: true` 进行人工确认
2. **权限最小化**: 只授予必要的权限
3. **审计日志**: 启用详细日志记录

### 3. 监控和告警

1. **Prometheus 指标**: 监控修复成功率和耗时
2. **告警规则**: 设置修复失败率告警
3. **日志分析**: 定期分析修复日志

## 故障排除

### 常见问题

1. **策略不生效**
   - 检查策略是否启用
   - 验证目标选择器是否正确
   - 查看 Operator 日志

2. **修复动作失败**
   - 检查权限配置
   - 验证目标资源状态
   - 查看修复日志

3. **监控指标异常**
   - 检查 Prometheus 配置
   - 验证 ServiceMonitor
   - 查看指标端点

### 调试技巧

```bash
# 查看策略状态
kubectl describe selfhealingpolicy <policy-name>

# 查看修复事件
kubectl get events --field-selector involvedObject.name=<policy-name>

# 查看 Operator 日志
kubectl logs deployment/selfhealing-operator -n selfhealing-system -f

# 查看监控指标
kubectl port-forward service/selfhealing-operator-metrics 8080:8080 -n selfhealing-system
curl http://localhost:8080/metrics | grep selfhealing_
```

## 扩展开发

### 自定义检测器

```go
// 实现自定义检测器
type CustomDetector struct {
    // 检测逻辑
}

func (d *CustomDetector) Detect(ctx context.Context, target client.Object, condition DetectionCondition) (bool, error) {
    // 自定义检测逻辑
    return true, nil
}
```

### 自定义修复器

```go
// 实现自定义修复器
type CustomHealer struct {
    // 修复逻辑
}

func (h *CustomHealer) Execute(ctx context.Context, target client.Object, action HealingAction) error {
    // 自定义修复逻辑
    return nil
}
```

## 支持与帮助

如有问题，请通过以下方式联系：

- 提交 Issue: [GitHub Issues](https://github.com/pwxwmm/k8s_operator_sre/issues)
- 技术讨论: [GitHub Discussions](https://github.com/pwxwmm/k8s_operator_sre/discussions)
- 邮箱: 1300042631@qq.com

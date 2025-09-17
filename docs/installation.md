# Self-Healing Operator 安装指南

## 作者信息

**姓名**: mmwei3  
**邮箱**: 
- 1300042631@qq.com
- mmwei3@iflytek.com

**项目信息**:
- 创建日期: 2025年08月22日
- 天气: 多云
- 时间: 下午

## 前置要求

### 系统要求
- Kubernetes 1.20+
- kubectl 1.20+
- Helm 3.0+ (可选)

### 权限要求
- 集群管理员权限
- 能够创建 CRD、ServiceAccount、ClusterRole 等资源

## 安装步骤

### 1. 克隆项目

```bash
git clone https://github.com/pwxwmm/k8s_operator_sre.git
cd k8s_operator_sre
```

### 2. 创建命名空间

```bash
kubectl create namespace selfhealing-system
```

### 3. 部署 CRD

```bash
# 部署 SelfHealingPolicy CRD
kubectl apply -f config/crd/bases/selfhealing.mmwei3.io_selfhealingpolicies.yaml

# 验证 CRD 是否创建成功
kubectl get crd selfhealingpolicies.selfhealing.mmwei3.io
```

### 4. 部署 RBAC

```bash
# 部署 ServiceAccount、ClusterRole、ClusterRoleBinding
kubectl apply -f config/rbac/rbac.yaml

# 验证 RBAC 是否创建成功
kubectl get serviceaccount selfhealing-operator -n selfhealing-system
kubectl get clusterrole selfhealing-operator
kubectl get clusterrolebinding selfhealing-operator
```

### 5. 部署 Operator

```bash
# 部署 Operator 和配置文件
kubectl apply -f deploy/manager.yaml

# 验证 Operator 是否运行正常
kubectl get pods -n selfhealing-system
kubectl logs -f deployment/selfhealing-operator -n selfhealing-system
```

### 6. 验证安装

```bash
# 检查 Operator 状态
kubectl get deployment selfhealing-operator -n selfhealing-system

# 检查服务
kubectl get service selfhealing-operator-metrics -n selfhealing-system

# 检查配置
kubectl get configmap selfhealing-config -n selfhealing-system
```

## 配置 Prometheus 监控

### 1. 部署 ServiceMonitor (如果使用 Prometheus Operator)

```bash
# 部署 ServiceMonitor
kubectl apply -f config/prometheus/servicemonitor.yaml

# 验证 ServiceMonitor
kubectl get servicemonitor selfhealing-operator -n selfhealing-system
```

### 2. 配置 Prometheus 抓取

如果使用独立的 Prometheus，需要将以下配置添加到 `prometheus.yml`：

```yaml
scrape_configs:
  - job_name: 'selfhealing-operator'
    static_configs:
      - targets: ['selfhealing-operator-metrics.selfhealing-system.svc.cluster.local:8080']
    metrics_path: '/metrics'
    scrape_interval: 30s
```

### 3. 部署告警规则

```bash
# 部署告警规则配置
kubectl apply -f config/prometheus/prometheus-config.yaml

# 验证配置
kubectl get configmap prometheus-alert-rules -n selfhealing-system
```

## 部署示例策略

### 1. 部署 DaemonSet Pod 修复策略

```bash
# 部署 node-exporter 等 DaemonSet Pod 的自动修复策略
kubectl apply -f examples/daemonset-pod-healing.yaml

# 验证策略
kubectl get selfhealingpolicy -A
```

### 2. 部署节点修复策略

```bash
# 部署节点自动修复策略
kubectl apply -f examples/node-healing.yaml

# 验证策略
kubectl get selfhealingpolicy -A
```

## 验证功能

### 1. 检查策略状态

```bash
# 查看所有修复策略
kubectl get selfhealingpolicy -A

# 查看策略详情
kubectl describe selfhealingpolicy daemonset-pod-healing -n kube-system

# 查看策略状态
kubectl get selfhealingpolicy daemonset-pod-healing -n kube-system -o yaml
```

### 2. 查看监控指标

```bash
# 访问 metrics 端点
kubectl port-forward service/selfhealing-operator-metrics 8080:8080 -n selfhealing-system

# 在另一个终端查看指标
curl http://localhost:8080/metrics | grep selfhealing_
```

### 3. 测试修复功能

```bash
# 手动删除一个 node-exporter pod 来测试自动修复
kubectl delete pod -l app=node-exporter -n kube-system --force

# 观察 Operator 日志
kubectl logs -f deployment/selfhealing-operator -n selfhealing-system
```

## 故障排除

### 常见问题

1. **Operator 无法启动**
   ```bash
   # 检查 RBAC 权限
   kubectl auth can-i create pods --as=system:serviceaccount:selfhealing-system:selfhealing-operator
   
   # 检查日志
   kubectl logs deployment/selfhealing-operator -n selfhealing-system
   ```

2. **策略不生效**
   ```bash
   # 检查策略是否启用
   kubectl get selfhealingpolicy <policy-name> -o jsonpath='{.spec.enabled}'
   
   # 检查目标选择器
   kubectl describe selfhealingpolicy <policy-name>
   ```

3. **监控指标不显示**
   ```bash
   # 检查 ServiceMonitor
   kubectl get servicemonitor selfhealing-operator -n selfhealing-system
   
   # 检查 Prometheus 配置
   kubectl get prometheus -n monitoring
   ```

### 日志级别调整

```bash
# 修改 ConfigMap 调整日志级别
kubectl edit configmap selfhealing-config -n selfhealing-system

# 重启 Operator
kubectl rollout restart deployment/selfhealing-operator -n selfhealing-system
```

## 卸载

### 1. 删除修复策略

```bash
# 删除所有修复策略
kubectl delete selfhealingpolicy --all --all-namespaces
```

### 2. 删除 Operator

```bash
# 删除 Operator
kubectl delete -f deploy/manager.yaml

# 删除 RBAC
kubectl delete -f config/rbac/rbac.yaml

# 删除 CRD
kubectl delete -f config/crd/bases/selfhealing.mmwei3.io_selfhealingpolicies.yaml

# 删除命名空间
kubectl delete namespace selfhealing-system
```

## 安全注意事项

1. **权限最小化**: Operator 使用最小必要权限运行
2. **网络安全**: 确保 metrics 端点只对 Prometheus 开放
3. **敏感操作**: 危险操作（如 DrainNode）需要人工确认
4. **审计日志**: 所有修复操作都会记录审计日志

## 支持与帮助

如有问题，请通过以下方式联系：

- 提交 Issue: [GitHub Issues](https://github.com/pwxwmm/k8s_operator_sre/issues)
- 技术讨论: [GitHub Discussions](https://github.com/pwxwmm/k8s_operator_sre/discussions)
- 邮箱: 1300042631@qq.com

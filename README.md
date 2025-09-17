# Kubernetes Self-Healing Operator

## 🎯 项目概述

Kubernetes Self-Healing Operator 是一个专门为大规模 Kubernetes 集群设计的自动化故障修复 Operator。它能够自动检测 Pod 和节点异常，并根据预定义的修复策略自动执行修复操作，显著降低运维成本，提升集群可用性。
我当前是在运管平台的webhook+altermanager+prometheus+ansible-playbook方式在外部实现的这套告警自动化或者说半自动化的方式，觉得相比k8s内部自身维护k8s内部的状态，operator应该是更佳优雅易扩展，结合之前第一次写operator的项目(https://github.com/pwxwmm/k8s_operator_train,https://mmwei.blog.csdn.net/article/details/151804974?fromshare=blogdetail&sharetype=blogdetail&sharerId=151804974&sharerefer=PC&sharesource=qq_28513801&sharefrom=from_link)经验，写了这个告警半自愈或者说预处理的一个operator，本项目在有时间的情况下会持续更新，结合生产经验。

- 对应的博稳https://mmwei.blog.csdn.net/article/details/151806833?fromshare=blogdetail&sharetype=blogdetail&sharerId=151806833&sharerefer=PC&sharesource=qq_28513801&sharefrom=from_link
## ✨ 核心特性

### 🔧 多层自愈能力
- **Pod 层修复**: 自动检测 DaemonSet（如 node_exporter、npu_exporter）等关键 Pod 异常，执行删除重建
- **节点层修复**: 智能识别节点 NotReady 状态，根据日志关键字自动执行修复操作
- **集群层监控**: 检测大规模异常模式，避免盲目修复，智能升级告警

### 🎛️ 灵活配置策略
- **CRD 化配置**: 通过 SelfHealingPolicy 和 SelfHealingRule 自定义修复策略
- **可插拔动作**: 支持 deletePod、restartService、drainNode 等多种修复动作
- **场景化规则**: 支持基于日志关键字、指标阈值等多维度检测规则

### 🛡️ 安全与可靠性
- **失败兜底**: 修复失败自动升级为告警，避免无限重启
- **重试控制**: 可配置最大重试次数，防止死循环
- **人工确认**: 集群级别操作支持人工确认机制
- **审计日志**: 完整的操作记录和审计跟踪

## 🚀 项目价值

### 对 SRE 团队的价值
1. **降低人工干预成本**: 自动化处理常见故障，释放 SRE 精力关注复杂问题
2. **提升响应速度**: 秒级故障检测和修复，远超人工响应时间
3. **标准化运维流程**: 固化最佳实践，减少人为错误
4. **可扩展性**: 支持 1200+ 节点大规模集群的自动化管理

### 对业务的价值
1. **提升系统可用性**: 快速自愈能力显著降低服务中断时间
2. **降低成本**: 减少故障导致的业务损失和人力成本
3. **增强稳定性**: 预防性维护和智能故障处理

## 📁 项目结构

```
k8s_operator_sre/
├── api/                          # API 定义
│   └── v1alpha1/                 # CRD 定义
│       ├── selfhealing_types.go
│       └── groupversion_info.go
├── cmd/                          # 主程序入口
│   └── manager/
│       └── main.go
├── controllers/                  # 控制器逻辑
│   ├── selfhealingpolicy_controller.go
│   ├── podhealing_controller.go
│   └── nodehealing_controller.go
├── pkg/                          # 核心包
│   ├── healing/                  # 修复逻辑
│   │   └── healer.go
│   ├── detection/                # 检测逻辑
│   │   └── detector.go
│   └── monitoring/               # 监控集成
│       └── metrics.go
├── config/                       # 配置文件
│   ├── crd/                      # CRD YAML
│   │   └── bases/
│   ├── rbac/                     # RBAC 配置
│   │   └── rbac.yaml
│   ├── prometheus/               # Prometheus 配置
│   │   ├── servicemonitor.yaml
│   │   └── prometheus-config.yaml
│   └── samples/                  # 示例配置
├── deploy/                       # 部署文件
│   └── manager.yaml
├── examples/                     # 使用示例
│   ├── daemonset-pod-healing.yaml
│   └── node-healing.yaml
├── docs/                         # 文档
│   ├── installation.md
│   ├── usage.md
│   └── blog.md
├── Dockerfile                    # 容器镜像构建
├── Makefile                      # 构建脚本
└── go.mod                        # Go 模块定义
```

## 🔧 快速开始

### 1. 部署 Operator

```bash
# 应用 CRD
kubectl apply -f config/crd/

# 部署 Operator
kubectl apply -f deploy/
```

### 2. 创建修复策略

```yaml
apiVersion: selfhealing.mmwei3.io/v1alpha1
kind: SelfHealingPolicy
metadata:
  name: daemonset-pod-healing
spec:
  targetType: "Pod"
  targetSelector:
    matchLabels:
      app: node-exporter
  rules:
  - name: "pod-not-running"
    condition:
      type: "PodStatus"
      status: "NotRunning"
    action:
      type: "DeletePod"
      maxRetries: 3
```

### 3. 监控修复状态

```bash
# 查看修复策略状态
kubectl get selfhealingpolicy

# 查看修复事件
kubectl describe selfhealingpolicy daemonset-pod-healing
```

## 📊 支持的修复场景

### Pod 层修复
- ✅ DaemonSet Pod 异常（node_exporter、npu_exporter 等）
- ✅ Deployment Pod 重启循环
- ✅ 容器内存/CPU 异常
- ✅ 镜像拉取失败

### 节点层修复
- ✅ 节点 NotReady 状态
- ✅ kubelet 服务异常
- ✅ 容器运行时异常
- ✅ 磁盘空间不足

### 集群层监控
- ✅ 大规模节点异常检测
- ✅ 网络分区识别
- ✅ 控制平面健康监控

## 📈 Prometheus 监控集成

### 🎯 监控指标
- **策略指标**: 活跃策略数量、总策略数量、策略状态
- **检测指标**: 检测操作总数、检测失败率、检测耗时
- **修复指标**: 修复操作总数、修复成功率、修复耗时分布
- **资源指标**: 监控的 Pod/节点数量、错误统计
- **性能指标**: 控制器操作耗时、协调操作耗时

### 🚨 告警规则
- **修复失败率告警**: 修复失败率超过30%时告警
- **无活跃策略告警**: 没有活跃策略时告警
- **修复操作过多告警**: 修复操作过于频繁时告警
- **控制器错误告警**: 控制器发生错误时告警

### 📊 监控配置
```bash
# 部署 ServiceMonitor
kubectl apply -f config/prometheus/servicemonitor.yaml

# 配置 Prometheus 抓取
kubectl apply -f config/prometheus/prometheus-config.yaml

# 访问监控指标
kubectl port-forward service/selfhealing-operator-metrics 8080:8080 -n selfhealing-system
curl http://localhost:8080/metrics | grep selfhealing_
```

## 🔮 未来规划

- [x] Prometheus/Alertmanager 联动：告警自动修复 ✅
- [ ] 自动扩缩容修复：智能节点迁移和扩容
- [ ] 日志智能分析：集成异常检测模型
- [ ] 机器学习优化：基于历史数据的修复策略优化
- [ ] Webhook 集成：支持外部系统触发修复

## 📖 相关文档

- [安装指南](docs/installation.md) - 详细的安装和配置说明
- [使用指南](docs/usage.md) - 策略配置和使用示例
- [技术博客](docs/blog.md) - 项目背景、技术架构和最佳实践
- [项目博客](https://mmwei.blog.csdn.net/article/details/151804974) - 技术分享和经验总结

## 📞 支持与反馈

如有问题或建议，欢迎通过以下方式联系：

- 提交 Issue: [GitHub Issues](https://github.com/pwxwmm/k8s_operator_sre/issues)
- 技术讨论: [GitHub Discussions](https://github.com/pwxwmm/k8s_operator_sre/discussions)

## 📄 许可证

本项目采用 MIT 许可证，详见 [LICENSE](LICENSE) 文件。

---

## 👨‍💻 项目作者

**姓名**: mmwei3  
**邮箱**: 
- 1300042631@qq.com
- mmwei3@iflytek.com

**项目信息**:
- 创建日期: 2025年08月22日
- 天气: 多云
- 时间: 下午

**项目愿景**: 让 Kubernetes 集群拥有自我修复能力，让 SRE 工作更加高效和智能。

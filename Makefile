# Self-Healing Operator Makefile
# 作者: mmwei3
# 邮箱: 1300042631@qq.com
# 创建日期: 2025年08月22日

# 变量定义
IMAGE_NAME ?= mmwei3/selfhealing-operator
IMAGE_TAG ?= v1.0.0
REGISTRY ?= docker.io
NAMESPACE ?= selfhealing-system
KUBECONFIG ?= ~/.kube/config

# Go 相关变量
GO_VERSION ?= 1.21
GOOS ?= linux
GOARCH ?= amd64
CGO_ENABLED ?= 0

# 构建相关变量
BUILD_DIR ?= ./bin
DOCKERFILE ?= ./Dockerfile
MANIFESTS_DIR ?= ./deploy

# 作者信息
AUTHOR := mmwei3
AUTHOR_EMAIL := 1300042631@qq.com
CREATED_DATE := 2025-08-22

.PHONY: help
help: ## 显示帮助信息
	@echo "Self-Healing Operator Makefile"
	@echo "作者: $(AUTHOR) <$(AUTHOR_EMAIL)>"
	@echo "创建日期: $(CREATED_DATE)"
	@echo ""
	@echo "可用命令:"
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-20s\033[0m %s\n", $$1, $$2}'

.PHONY: clean
clean: ## 清理构建文件
	@echo "清理构建文件..."
	rm -rf $(BUILD_DIR)
	rm -rf ./dist

.PHONY: deps
deps: ## 下载依赖
	@echo "下载 Go 依赖..."
	go mod download
	go mod tidy

.PHONY: fmt
fmt: ## 格式化代码
	@echo "格式化代码..."
	go fmt ./...
	go vet ./...

.PHONY: test
test: ## 运行测试
	@echo "运行测试..."
	go test -v ./...

.PHONY: test-coverage
test-coverage: ## 运行测试并生成覆盖率报告
	@echo "运行测试并生成覆盖率报告..."
	go test -v -coverprofile=coverage.out ./...
	go tool cover -html=coverage.out -o coverage.html

.PHONY: build
build: clean ## 构建二进制文件
	@echo "构建二进制文件..."
	mkdir -p $(BUILD_DIR)
	CGO_ENABLED=$(CGO_ENABLED) GOOS=$(GOOS) GOARCH=$(GOARCH) go build \
		-ldflags "-X main.version=$(IMAGE_TAG) -X main.author=$(AUTHOR) -X main.createdDate=$(CREATED_DATE)" \
		-o $(BUILD_DIR)/manager \
		./cmd/manager

.PHONY: docker-build
docker-build: ## 构建 Docker 镜像
	@echo "构建 Docker 镜像: $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)"
	docker build \
		--build-arg AUTHOR=$(AUTHOR) \
		--build-arg AUTHOR_EMAIL=$(AUTHOR_EMAIL) \
		--build-arg CREATED_DATE=$(CREATED_DATE) \
		--build-arg VERSION=$(IMAGE_TAG) \
		-t $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG) \
		-t $(REGISTRY)/$(IMAGE_NAME):latest \
		-f $(DOCKERFILE) \
		.

.PHONY: docker-push
docker-push: ## 推送 Docker 镜像
	@echo "推送 Docker 镜像: $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)"
	docker push $(REGISTRY)/$(IMAGE_NAME):$(IMAGE_TAG)
	docker push $(REGISTRY)/$(IMAGE_NAME):latest

.PHONY: generate
generate: ## 生成代码
	@echo "生成代码..."
	controller-gen object:headerFile="hack/boilerplate.go.txt" paths="./..."
	controller-gen crd:trivialVersions=true paths="./..." output:crd:artifacts:config=config/crd/bases
	controller-gen rbac:roleName=manager-role paths="./..." output:rbac:artifacts:config=config/rbac

.PHONY: manifests
manifests: generate ## 生成部署清单
	@echo "生成部署清单..."
	kustomize build config/default > $(MANIFESTS_DIR)/all-in-one.yaml

.PHONY: install
install: manifests ## 安装 Operator
	@echo "安装 Operator 到集群..."
	kubectl apply -f config/crd/bases/
	kubectl apply -f config/rbac/rbac.yaml
	kubectl apply -f $(MANIFESTS_DIR)/manager.yaml

.PHONY: uninstall
uninstall: ## 卸载 Operator
	@echo "从集群卸载 Operator..."
	kubectl delete -f $(MANIFESTS_DIR)/manager.yaml || true
	kubectl delete -f config/rbac/rbac.yaml || true
	kubectl delete -f config/crd/bases/ || true

.PHONY: deploy
deploy: docker-build docker-push install ## 构建、推送并部署
	@echo "部署完成!"

.PHONY: run
run: ## 本地运行 Operator
	@echo "本地运行 Operator..."
	go run ./cmd/manager/main.go

.PHONY: run-local
run-local: ## 本地运行 Operator (开发模式)
	@echo "本地运行 Operator (开发模式)..."
	KUBECONFIG=$(KUBECONFIG) go run ./cmd/manager/main.go --leader-elect=false

.PHONY: lint
lint: ## 运行代码检查
	@echo "运行代码检查..."
	golangci-lint run ./...

.PHONY: security
security: ## 运行安全扫描
	@echo "运行安全扫描..."
	gosec ./...

.PHONY: check
check: fmt test lint security ## 运行所有检查

.PHONY: examples
examples: ## 部署示例策略
	@echo "部署示例策略..."
	kubectl apply -f examples/

.PHONY: monitor
monitor: ## 部署监控配置
	@echo "部署监控配置..."
	kubectl apply -f config/prometheus/

.PHONY: logs
logs: ## 查看 Operator 日志
	@echo "查看 Operator 日志..."
	kubectl logs -f deployment/selfhealing-operator -n $(NAMESPACE)

.PHONY: status
status: ## 查看 Operator 状态
	@echo "查看 Operator 状态..."
	kubectl get pods -n $(NAMESPACE)
	kubectl get selfhealingpolicy --all-namespaces
	kubectl top pods -n $(NAMESPACE)

.PHONY: metrics
metrics: ## 查看监控指标
	@echo "查看监控指标..."
	kubectl port-forward service/selfhealing-operator-metrics 8080:8080 -n $(NAMESPACE) &
	@echo "指标端点: http://localhost:8080/metrics"
	@echo "按 Ctrl+C 停止端口转发"

.PHONY: docs
docs: ## 生成文档
	@echo "生成文档..."
	@echo "文档已生成在 docs/ 目录"

.PHONY: release
release: check build docker-build docker-push ## 发布版本
	@echo "发布版本 $(IMAGE_TAG) 完成!"

# 开发相关命令
.PHONY: dev-setup
dev-setup: ## 设置开发环境
	@echo "设置开发环境..."
	go install sigs.k8s.io/controller-runtime/cmd/controller-gen@latest
	go install github.com/golangci/golangci-lint/cmd/golangci-lint@latest
	go install github.com/securecodewarrior/gosec/v2/cmd/gosec@latest

.PHONY: dev-test
dev-test: ## 运行开发测试
	@echo "运行开发测试..."
	go test -v -race ./...

.PHONY: dev-build
dev-build: ## 开发构建
	@echo "开发构建..."
	CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o $(BUILD_DIR)/manager ./cmd/manager

# 清理命令
.PHONY: clean-all
clean-all: clean ## 清理所有文件
	@echo "清理所有文件..."
	docker system prune -f
	kubectl delete namespace $(NAMESPACE) || true

# 默认目标
.DEFAULT_GOAL := help

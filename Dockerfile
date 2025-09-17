# Self-Healing Operator Dockerfile
# 作者: mmwei3
# 邮箱: 1300042631@qq.com
# 创建日期: 2025年08月22日

# 构建参数
ARG AUTHOR=mmwei3
ARG AUTHOR_EMAIL=1300042631@qq.com
ARG CREATED_DATE=2025-08-22
ARG VERSION=v1.0.0

# 多阶段构建 - 构建阶段
FROM golang:1.21-alpine AS builder

# 设置构建参数
ARG AUTHOR
ARG AUTHOR_EMAIL
ARG CREATED_DATE
ARG VERSION

# 添加标签信息
LABEL maintainer="${AUTHOR} <${AUTHOR_EMAIL}>" \
      version="${VERSION}" \
      created_date="${CREATED_DATE}" \
      description="Kubernetes Self-Healing Operator" \
      org.opencontainers.image.title="Self-Healing Operator" \
      org.opencontainers.image.description="Automated fault repair operator for Kubernetes clusters" \
      org.opencontainers.image.authors="${AUTHOR} <${AUTHOR_EMAIL}>" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.created="${CREATED_DATE}"

# 安装必要的工具
RUN apk add --no-cache git make ca-certificates tzdata

# 设置工作目录
WORKDIR /workspace

# 复制 go mod 文件
COPY go.mod go.mod
COPY go.sum go.sum

# 下载依赖
RUN go mod download

# 复制源代码
COPY . .

# 构建二进制文件
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build \
    -ldflags "-X main.version=${VERSION} -X main.author=${AUTHOR} -X main.createdDate=${CREATED_DATE}" \
    -a -installsuffix cgo \
    -o manager ./cmd/manager

# 运行阶段
FROM alpine:3.18

# 设置构建参数
ARG AUTHOR
ARG AUTHOR_EMAIL
ARG CREATED_DATE
ARG VERSION

# 添加标签信息
LABEL maintainer="${AUTHOR} <${AUTHOR_EMAIL}>" \
      version="${VERSION}" \
      created_date="${CREATED_DATE}" \
      description="Kubernetes Self-Healing Operator" \
      org.opencontainers.image.title="Self-Healing Operator" \
      org.opencontainers.image.description="Automated fault repair operator for Kubernetes clusters" \
      org.opencontainers.image.authors="${AUTHOR} <${AUTHOR_EMAIL}>" \
      org.opencontainers.image.version="${VERSION}" \
      org.opencontainers.image.created="${CREATED_DATE}"

# 安装必要的工具
RUN apk add --no-cache ca-certificates tzdata curl

# 创建非 root 用户
RUN adduser -D -s /bin/sh -u 65532 operator

# 设置工作目录
WORKDIR /

# 从构建阶段复制二进制文件
COPY --from=builder /workspace/manager .

# 创建必要的目录
RUN mkdir -p /tmp /etc/selfhealing && \
    chown -R operator:operator /tmp /etc/selfhealing

# 设置用户
USER operator:operator

# 暴露端口
EXPOSE 8080 8081

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:8081/healthz || exit 1

# 启动命令
ENTRYPOINT ["/manager"]

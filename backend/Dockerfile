# ============================================================
# Stage 1: Build Go binary
# ============================================================
FROM golang:1.26-alpine AS builder

# 国内源：Go module 代理
ENV GOPROXY=https://goproxy.cn,direct \
    CGO_ENABLED=0 \
    GOOS=linux \
    GOARCH=amd64

# 国内源：Alpine apk 镜像
RUN sed -i 's|dl-cdn.alpinelinux.org|mirrors.tuna.tsinghua.edu.cn|g' /etc/apk/repositories

RUN apk add --no-cache gcc musl-dev

WORKDIR /build

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# seed.sql 被 gitignore，构建时现场生成，避免干净 checkout / CI 因缺文件失败
RUN go run ./cmd/generate-seed

RUN go build -ldflags="-s -w" -o server ./cmd/server

# ============================================================
# Stage 2: Runtime image
# ============================================================
FROM alpine:3.21

# 国内源：Alpine apk 镜像
RUN sed -i 's|dl-cdn.alpinelinux.org|mirrors.tuna.tsinghua.edu.cn|g' /etc/apk/repositories

# 安装 ca-certificates 和 tzdata
RUN apk add --no-cache ca-certificates tzdata

WORKDIR /app

# 从构建阶段复制二进制
COPY --from=builder /build/server .

# 创建数据目录和上传目录
RUN mkdir -p /app/data/uploads /app/data/backups /app/migrations && \
    chmod 755 /app/data/uploads && \
    adduser -D -h /app appuser && \
    chown -R appuser:appuser /app/data

# 复制迁移文件
COPY migrations/ migrations/

# 复制 seed 文件（构建阶段生成）
COPY --from=builder /build/data/seed.sql data/

# 健康检查
HEALTHCHECK --interval=30s --timeout=3s --start-period=5s --retries=3 \
    CMD wget -qO- http://localhost:8080/health || exit 1

EXPOSE 8080

USER appuser

ENTRYPOINT ["/app/server"]

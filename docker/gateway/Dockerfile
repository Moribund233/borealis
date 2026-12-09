# syntax=docker/dockerfile:1
# =============================================================================
# Borealis 网关镜像：OpenResty + 内嵌前端构建产物
#
# 多阶段构建，宿主机无需 Node/pnpm：
#   1. web-builder : Node 容器内构建前端（pnpm install + build）
#   2. runtime     : OpenResty 运行时 + 把 dist 复制到 /var/www/borealis-web
#
# 构建上下文是**仓库根**（见 docker-compose.yml 的 gateway.build.context），
# 因为前端产物要从 frontend/ 取，nginx.conf 与网关镜像的定义都在仓库根下。
#
# nginx.conf 仍由 compose 只读挂载，便于按环境调整；镜像本身不内嵌配置。
# =============================================================================

FROM node:22-alpine AS web-builder

# 国内源：Alpine apk 镜像 + npm registry
RUN sed -i 's|dl-cdn.alpinelinux.org|mirrors.tuna.tsinghua.edu.cn|g' /etc/apk/repositories
ENV NPM_CONFIG_REGISTRY=https://registry.npmmirror.com

# pnpm 版本与 package.json 的 packageManager 保持一致
RUN npm install -g pnpm@11.25.0

WORKDIR /build

# 先只复制依赖清单，让依赖层可缓存
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile

# 再复制源码并构建（tsc -b && vite build）
COPY frontend/ ./
RUN pnpm build

FROM openresty/openresty:alpine AS runtime

# 静态站根目录，与 nginx.conf 的 root 保持一致
COPY --from=web-builder /build/dist /var/www/borealis-web

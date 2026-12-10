# syntax=docker/dockerfile:1
# =============================================================================
# 实验室应用构建镜像（lab-builder）
#
# 注意：本文件刻意**不使用**任何 BuildKit 专属语法（如 COPY --chmod）。
# 在镜像源受限的环境里，`# syntax=docker/dockerfile:1` 会让构建器去拉
# docker/dockerfile:1 前端镜像，拉不到就整个构建失败——而这里并不需要它。
# 该行保留只是为了兼容不认识它的旧构建器（会当作注释忽略）。
#
# 职责：把 lab/apps/<name>/ 编译成 Go WebAssembly 产物，写到共享卷。
# 构建逻辑全部在 lab/cmd/labtool 里，与本机执行的是同一份代码——
# 这是刻意的：曾经有 build.ps1 与 entrypoint.sh 两份实现，很快就各自漂移了。
#
# 用法（见 compose 的 lab-builder 服务）：
#   docker compose run --rm lab-builder             # 构建全部应用
#   docker compose run --rm lab-builder chat        # 只构建 chat
# =============================================================================

# 版本与 backend/go.mod 的 go 指令保持一致；升级 Go 时两处一起改。
# wasm_exec.js 从这个镜像的 GOROOT 里取，因此它与编译器天然匹配。
FROM golang:1.26-alpine

# 构建产物的输出目录，compose 把卷挂到这里。
ENV LAB_OUT_DIR=/out

WORKDIR /src

# 先只复制模块清单，让依赖层可缓存。
COPY lab/go.mod lab/go.sum* ./
RUN go mod download 2>/dev/null || true

# 再复制源码（含 cmd/labtool 与模板）。
COPY lab/ ./

# 编译 labtool，避免每次运行时重新编译它。
RUN go build -o /usr/local/bin/labtool ./cmd/labtool

# 参数原样传给 labtool build：不给参数就是构建全部应用。
ENTRYPOINT ["/usr/local/bin/labtool", "build"]

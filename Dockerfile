# syntax=docker/dockerfile:1.7

# ---- 前端: React Router 预渲染产物 ----
FROM node:24-bookworm-slim AS web
WORKDIR /app/web
COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci
COPY web/ ./
RUN npm run build

# ---- 后端: 纯 Go (SQLite 驱动无 CGO), 静态二进制 ----
FROM golang:1.24-alpine AS server
WORKDIR /app
COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download
COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/random-api .

# ---- 运行 ----
# 时区数据由 time/tzdata 编进二进制, distroless/static 自带 CA 证书
FROM gcr.io/distroless/static-debian12
# 工作目录 /root, 数据在 /root/data (data.db / stats.json / url-cache.json), 端口 5003
WORKDIR /root
COPY --from=server /out/random-api ./random-api
COPY --from=web /app/web/build/client ./web/build/client
ENV TZ=Asia/Shanghai
EXPOSE 5003
ENTRYPOINT ["./random-api"]

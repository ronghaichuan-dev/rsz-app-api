# migrate 迁移工具独立镜像。构建上下文固定为仓库根目录：
#   docker buildx build -f cmd/migrate/Dockerfile -t <image> .
# 供 K8s Job 执行数据库迁移；内置各服务的 SQL 脚本，按 -a <app> 选择对应目录。

FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH:-$(go env GOARCH)} \
    go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -g 10001 rsz && \
    adduser -D -u 10001 -G rsz rsz

ENV TZ=UTC \
    APP_ENV=prod

WORKDIR /app

COPY --from=builder /out/migrate /app/migrate
# migrate -a <app> 读取 manifest/sql/<app>，因此内置全部服务迁移脚本。
COPY manifest/sql /app/manifest/sql

RUN mkdir -p /tmp && chown -R rsz:rsz /app /tmp

USER 10001:10001

ENTRYPOINT ["/app/migrate"]

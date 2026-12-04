# admin 服务独立镜像。构建上下文固定为仓库根目录：
#   docker buildx build -f cmd/admin/Dockerfile -t <image> .
# 各服务 Dockerfile 只构建自己的二进制，并只携带自身需要的运行时资源。

FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH:-$(go env GOARCH)} \
    go build -trimpath -ldflags="-s -w" -o /out/admin ./cmd/admin

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -g 10001 rsz && \
    adduser -D -u 10001 -G rsz rsz

ENV TZ=UTC \
    APP_ENV=prod \
    APP_CONFIG_DIR=/etc/rsz/admin

WORKDIR /app

COPY --from=builder /out/admin /app/admin

RUN mkdir -p /etc/rsz/admin /var/log/admin /tmp && \
    chown -R rsz:rsz /app /var/log/admin /tmp

USER 10001:10001
EXPOSE 8001

ENTRYPOINT ["/app/admin"]
CMD ["-e", "prod"]

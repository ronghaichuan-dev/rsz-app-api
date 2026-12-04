# kids 服务独立镜像。构建上下文固定为仓库根目录：
#   docker buildx build -f cmd/kids/Dockerfile -t <image> .
# 各服务 Dockerfile 只构建自己的二进制，并只携带自身需要的运行时资源。

FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH:-$(go env GOARCH)} \
    go build -trimpath -ldflags="-s -w" -o /out/kids ./cmd/kids

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -g 10001 rsz && \
    adduser -D -u 10001 -G rsz rsz

ENV TZ=UTC \
    APP_ENV=prod \
    APP_CONFIG_DIR=/etc/rsz/kids

WORKDIR /app

COPY --from=builder /out/kids /app/kids
# kids 服务使用 i18n.Init()，需要多语言文案目录。
COPY manifest/i18n /app/manifest/i18n

RUN mkdir -p /etc/rsz/kids /var/log/kids /tmp && \
    chown -R rsz:rsz /app /var/log/kids /tmp

USER 10001:10001
EXPOSE 8002

ENTRYPOINT ["/app/kids"]
CMD ["-e", "prod"]

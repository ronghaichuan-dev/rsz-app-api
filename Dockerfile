# syntax=docker/dockerfile:1

FROM golang:1.26-alpine AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

# 同时构建 task 与 migrate：migrate 供 K8s Job 执行数据库迁移使用。
ARG TARGETOS=linux
ARG TARGETARCH
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH:-$(go env GOARCH)} \
    go build -trimpath -ldflags="-s -w" -o /out/task ./cmd/task && \
    CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH:-$(go env GOARCH)} \
    go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

FROM alpine:3.20
RUN apk add --no-cache ca-certificates tzdata && \
    addgroup -g 10001 rsz && \
    adduser -D -u 10001 -G rsz rsz

ENV TZ=UTC \
    APP_ENV=prod \
    APP_CONFIG_DIR=/etc/rsz/task

WORKDIR /app

COPY --from=builder /out/task /app/task
COPY --from=builder /out/migrate /app/migrate
# 运行时相对路径依赖：i18n、Swagger 静态脚本、迁移 SQL。
COPY manifest/i18n /app/manifest/i18n
COPY manifest/static /app/manifest/static
COPY manifest/sql/task /app/manifest/sql/task

RUN mkdir -p /etc/rsz/task /var/log/task /tmp /var/lib/task/uploads && \
    chown -R rsz:rsz /app /var/log/task /tmp /var/lib/task/uploads

USER 10001:10001
EXPOSE 8003

ENTRYPOINT ["/app/task"]
CMD ["-e", "prod"]

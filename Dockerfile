# syntax=docker/dockerfile:1

# 构建阶段：静态编译，产物不依赖 libc
FROM golang:1.27-alpine AS build
WORKDIR /src
# 国内服务器直连 proxy.golang.org 会超时，默认走 goproxy.cn，可用 build-arg GOPROXY 覆盖
ARG GOPROXY=https://goproxy.cn,direct
ENV CGO_ENABLED=0 GOPROXY=${GOPROXY} GOTOOLCHAIN=local
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN go build -trimpath -ldflags="-s -w" -o /out/deepal-log-api ./cmd/server

# 运行阶段
FROM alpine:3.22
RUN apk add --no-cache tzdata && adduser -D -u 10001 app
ENV TZ=Asia/Shanghai
COPY --from=build /out/deepal-log-api /usr/local/bin/deepal-log-api
USER app
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s --start-period=15s --retries=3 \
  CMD wget -q -O /dev/null http://127.0.0.1:8080/healthz || exit 1
ENTRYPOINT ["deepal-log-api"]

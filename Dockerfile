# 第一阶段: 构建
FROM golang:1.17-alpine AS builder

RUN apk add --no-cache git

WORKDIR /build

# 先复制 go.mod, 利用 Docker 层缓存加速构建
COPY go.mod ./

# 复制全部源代码
COPY . .

# 生成 go.sum 并下载依赖, 然后静态编译
RUN go mod tidy -compat=1.17 && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o server main.go

# 第二阶段: 最小运行镜像
FROM alpine:3.15

RUN apk add --no-cache ca-certificates tzdata \
    && cp /usr/share/zoneinfo/Asia/Shanghai /etc/localtime \
    && echo "Asia/Shanghai" > /etc/timezone

WORKDIR /app

# 从构建阶段复制二进制文件
COPY --from=builder /build/server .

# 复制配置文件
COPY config.yaml .
COPY config.docker.yaml .

# 复制数据库 schema 和启动入口脚本
COPY static-files/newbee_mall_db_v2_schema.sql ./schema.sql
COPY docker-entrypoint.sh .
RUN chmod +x docker-entrypoint.sh

# 创建日志和静态文件上传目录
RUN mkdir -p log static

EXPOSE 8888

ENTRYPOINT ["./docker-entrypoint.sh"]
CMD ["./server"]

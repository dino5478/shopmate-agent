# 多阶段构建：编译 Go 网关，再放到最小镜像里
FROM golang:1.26-alpine AS build

WORKDIR /src
# 国内构建用 goproxy.cn
ENV GOPROXY=https://goproxy.cn,direct

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 go build -o /out/gateway ./cmd/server

FROM alpine:3.20
RUN apk add --no-cache ca-certificates
COPY --from=build /out/gateway /gateway
EXPOSE 8000
CMD ["/gateway"]

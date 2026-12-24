# 就离谱 API 多阶段构建：编译产物静态链接，运行镜像只带二进制与 CA 证书。
FROM golang:1.23-alpine AS build
WORKDIR /src

# 先只拷贝依赖清单，利用镜像层缓存。
COPY apps/api/go.mod apps/api/go.sum ./
RUN go mod download

COPY apps/api/ ./
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server

FROM gcr.io/distroless/static-debian12:nonroot
WORKDIR /app
COPY --from=build /out/server /app/server

EXPOSE 19765
USER nonroot:nonroot
ENTRYPOINT ["/app/server"]

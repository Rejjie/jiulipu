# 就离谱 前端镜像：pnpm 构建静态资源，nginx 托管并反代 /api 到 api 容器。
FROM node:20-alpine AS build
WORKDIR /app
RUN corepack enable

# 先装依赖，利用层缓存；web 单独安装，不依赖 monorepo 其余包。
COPY apps/web/package.json ./
RUN pnpm install --no-frozen-lockfile --allow-build=esbuild

COPY apps/web/ ./
# 同源部署：前端请求 /api，由下面的 nginx 反代到 api:19765。
ENV VITE_API_BASE=
RUN pnpm build

FROM nginx:1.27-alpine
COPY apps/web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=build /app/dist /usr/share/nginx/html
EXPOSE 80

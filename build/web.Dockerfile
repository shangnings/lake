FROM node:25-alpine AS builder

WORKDIR /app

ARG NPM_REGISTRY=https://registry.npmjs.org

COPY web/package.json web/package-lock.json ./
RUN --mount=type=cache,target=/root/.npm npm ci --registry=${NPM_REGISTRY}

COPY web ./
RUN npm run build

FROM nginx:1.27-alpine

COPY build/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY --from=builder /app/dist /usr/share/nginx/html

EXPOSE 80

# syntax=docker/dockerfile:1.7
FROM node:24-alpine AS build
WORKDIR /workspace
RUN corepack enable && corepack prepare pnpm@11.5.0 --activate
COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml frontend/tsconfig.base.json ./
COPY frontend/packages ./packages
COPY frontend/user-app ./user-app
# Install the versions recorded in the shared frontend lockfile.
RUN --mount=type=cache,target=/root/.local/share/pnpm/store pnpm install --store-dir=/root/.local/share/pnpm/store --frozen-lockfile
ARG VITE_API_BASE_URL=http://localhost:8080
ARG VITE_GRPC_WEB_BASE_URL=http://localhost:8099
ARG VITE_APP_ENV=local
ARG VITE_PAYMENT_PROVIDERS=
ENV VITE_PAYMENT_PROVIDERS=$VITE_PAYMENT_PROVIDERS
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL VITE_GRPC_WEB_BASE_URL=$VITE_GRPC_WEB_BASE_URL VITE_APP_ENV=$VITE_APP_ENV
RUN pnpm --filter user-app build
FROM nginx:stable-alpine@sha256:83cc137be6094da4a311e2882a048eb15d463ff06250f4c05dd611d27468bdce
RUN apk add --no-cache --upgrade busybox busybox-binsh ssl_client
COPY frontend/docker/nginx.conf /etc/nginx/conf.d/default.conf
# Nginx serves the finished site after the Node build stage exits.
COPY --from=build /workspace/user-app/dist /usr/share/nginx/html
EXPOSE 8080

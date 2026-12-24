# syntax=docker/dockerfile:1.7
FROM node:24-alpine AS build
WORKDIR /workspace
RUN corepack enable && corepack prepare pnpm@11.5.0 --activate
COPY frontend/package.json frontend/pnpm-lock.yaml frontend/pnpm-workspace.yaml frontend/tsconfig.base.json ./
COPY frontend/session-analytics-dashboard ./session-analytics-dashboard
# Install the versions recorded in the shared frontend lockfile.
RUN --mount=type=cache,target=/root/.local/share/pnpm/store pnpm install --store-dir=/root/.local/share/pnpm/store --frozen-lockfile
ARG VITE_API_BASE_URL=
ENV VITE_API_BASE_URL=$VITE_API_BASE_URL
RUN pnpm --filter @ecommerce/session-analytics-dashboard build
FROM nginxinc/nginx-unprivileged:stable-alpine@sha256:f5116ed4606f3eb015dd4a8e28cb9b351476dc0ad4bc6e9f93b19cec130cdf03
COPY frontend/session-analytics-dashboard/nginx.conf /etc/nginx/conf.d/default.conf
# Nginx serves the finished site after the Node build stage exits.
COPY --from=build /workspace/session-analytics-dashboard/dist /usr/share/nginx/html
EXPOSE 8080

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
FROM nginx:stable-alpine@sha256:83cc137be6094da4a311e2882a048eb15d463ff06250f4c05dd611d27468bdce
RUN apk add --no-cache --upgrade busybox busybox-binsh ssl_client
# The runtime must write only its PID and temporary request files as nginx.
RUN sed -i -e '/^user /d' -e 's@/var/run/nginx.pid@/tmp/nginx.pid@g' /etc/nginx/nginx.conf && chown -R nginx:nginx /var/cache/nginx
USER nginx
COPY frontend/session-analytics-dashboard/nginx.conf /etc/nginx/conf.d/default.conf
# Nginx serves the finished site after the Node build stage exits.
COPY --from=build /workspace/session-analytics-dashboard/dist /usr/share/nginx/html
EXPOSE 8080

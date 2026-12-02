# syntax=docker/dockerfile:1

# Build context is the repository root:
#   docker build -f frontend/Dockerfile -t fcos/frontend:dev .

FROM node:24.21.0-alpine AS build
WORKDIR /app

# Install from the lockfile first so dependency layers cache independently of
# application source changes.
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci

COPY frontend/ ./
RUN npm run build

FROM nginx:1.30.7-alpine

# Trivy blocks the build on HIGH and CRITICAL findings. A pinned Alpine base
# accumulates fixable CVEs as the package repository moves, and naming packages
# individually missed libxml2, busybox and openssl on different tags. Upgrade
# everything instead of tracking which package is behind.
RUN apk upgrade --no-cache

COPY deploy/nginx/nginx.conf /etc/nginx/nginx.conf
COPY deploy/nginx/default.conf /etc/nginx/conf.d/default.conf
COPY deploy/frontend/entrypoint.sh /entrypoint.sh
COPY --from=build /app/dist/frontend/browser /usr/share/nginx/html

RUN chown -R nginx:nginx /usr/share/nginx/html \
    && chmod 755 /entrypoint.sh

USER nginx
EXPOSE 8080

# Keep the upstream entrypoint so `docker run … nginx -t` works as written, and
# start the server in the foreground for the default command.
ENTRYPOINT ["/entrypoint.sh"]
CMD ["nginx", "-g", "daemon off;"]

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

FROM nginx:1.30.6-alpine

# The pinned nginx image predates the Alpine security update for libxslt
# (CVE-2026-125350, CVE-2026-87636, CVE-2026-9947). No published nginx tag
# carries the fixed package yet, so the one affected package is upgraded here.
# Trivy blocks the build on HIGH and CRITICAL findings, so this stays until a
# pinned nginx tag ships the fix.
RUN apk upgrade --no-cache libxslt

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

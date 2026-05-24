# =========================
# Stage 1: build Flutter web
# =========================
FROM debian:bookworm-slim AS builder

ARG API_BASE=/api-proxy
ENV DEBIAN_FRONTEND=noninteractive

RUN apt-get update && apt-get install -y --no-install-recommends \
        git curl ca-certificates xz-utils unzip bash \
    && rm -rf /var/lib/apt/lists/*

# Flutter SDK
ARG FLUTTER_VERSION=3.24.3
RUN git clone --depth 1 --branch ${FLUTTER_VERSION} https://github.com/flutter/flutter.git /opt/flutter
ENV PATH="/opt/flutter/bin:/opt/flutter/bin/cache/dart-sdk/bin:${PATH}"
RUN git config --global --add safe.directory /opt/flutter && \
    flutter config --no-analytics && \
    flutter precache --web

WORKDIR /app
COPY pubspec.yaml ./
COPY pubspec.lock* ./

# 工程未必有 web/ 目录，先生成；不会覆盖 lib/
RUN flutter create --platforms=web --project-name india_betting_client . || true

COPY . .

RUN flutter pub get
RUN flutter build web --release --web-renderer html --dart-define=API_BASE=${API_BASE}

# =========================
# Stage 2: nginx
# =========================
FROM nginx:1.27-alpine

COPY --from=builder /app/build/web /usr/share/nginx/html
COPY nginx.conf /etc/nginx/conf.d/default.conf

EXPOSE 80

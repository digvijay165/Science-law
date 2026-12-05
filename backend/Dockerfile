# LegalEase AI backend – production image.
# Works on any Docker host (Render, Railway, Fly.io, a VPS). Keep exactly ONE instance:
# SQLite and the in-memory rate limiter are single-process by design.

# ---- build ----
FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/seed ./cmd/seed \
 && CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/demo ./cmd/demo

# ---- run ----
FROM debian:bookworm-slim
# Tesseract (English + Hindi) and poppler give OCR for images and PDFs. All free and local.
RUN apt-get update \
 && apt-get install -y --no-install-recommends ca-certificates tzdata tesseract-ocr tesseract-ocr-eng tesseract-ocr-hin poppler-utils \
 && rm -rf /var/lib/apt/lists/* \
 && useradd --system --uid 10001 --home /app app
WORKDIR /app
COPY --from=build /out/ /app/bin/
COPY content/ /app/content/
COPY docker-entrypoint.sh /app/docker-entrypoint.sh
RUN chmod 0755 /app/docker-entrypoint.sh && mkdir -p /app/data /app/demo-files && chown app:app /app/data /app/demo-files

# Mount a persistent disk at /app/data: database, encrypted uploads and backups live there.
VOLUME ["/app/data"]
ENV APP_ENV=production \
    DB_PATH=/app/data/legalease.db \
    STORAGE_DIR=/app/data/storage \
    BACKUP_DIR=/app/data/backups \
    PORT=9000
EXPOSE 9000
ENTRYPOINT ["/app/docker-entrypoint.sh"]

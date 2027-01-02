# Production image for a single Render web service: the Go API serves the
# built React frontend (STATIC_DIR) and runs the worker embedded
# (EMBED_WORKER=true), so one free service hosts the whole CRM.

# --- Frontend build ---
FROM node:22-alpine AS frontend
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY frontend/ ./
RUN npm run build

# --- Backend build ---
FROM golang:1.23-alpine AS backend
WORKDIR /src/backend
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -o /out/forgecrm-api ./cmd/api \
 && CGO_ENABLED=0 go build -trimpath -o /out/forgecrm-worker ./cmd/worker

# --- Runtime ---
FROM alpine:3.20
RUN apk add --no-cache ca-certificates \
 && adduser -D -u 10001 forgecrm
COPY --from=backend /out/forgecrm-api /usr/local/bin/forgecrm-api
COPY --from=backend /out/forgecrm-worker /usr/local/bin/forgecrm-worker
COPY --from=frontend /src/frontend/dist /app/public
USER forgecrm
ENV APP_ENV=production \
    STATIC_DIR=/app/public \
    EMBED_WORKER=true
# Render injects PORT; the API binds :PORT when HTTP_ADDR is unset.
EXPOSE 10000
HEALTHCHECK --interval=30s --timeout=5s --start-period=20s --retries=3 \
  CMD wget -qO- "http://127.0.0.1:${PORT:-8080}/healthz" || exit 1
CMD ["/usr/local/bin/forgecrm-api"]

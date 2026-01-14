FROM golang:1.21 AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY cmd/ ./cmd/
COPY internal/ ./internal/
COPY migrations/ ./migrations/
COPY ui/ ./ui/
ENV CGO_ENABLED=0
RUN go build -o /app/logs-management ./cmd/server

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/logs-management /app/logs-management
COPY --from=builder /app/migrations /app/migrations
COPY --from=builder /app/ui /app/ui

ENV CONTAINERS_DIR=/containers
ENV LOG_CONTAINER_NAME=
ENV LOG_CONTAINER_ID=
ENV DB_PATH=/data/logs.db
ENV SCHEMA_PATH=/app/migrations/schema.sql
ENV HTTP_ADDR=:8080
ENV RETENTION_DAYS=14
ENV START_AT_END=true
ENV POLL_INTERVAL=500ms
ENV LOGS_LIMIT=500
ENV UI_DIR=/app/ui

EXPOSE 8080
VOLUME ["/data"]
ENTRYPOINT ["/app/logs-management"]

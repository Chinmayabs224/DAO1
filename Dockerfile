# Multi-stage build for Go backend
FROM golang:1.21-alpine AS backend-builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates tzdata

WORKDIR /app

# Copy go mod files first for better caching
COPY backend/go.mod backend/go.sum ./
RUN go mod download

# Copy backend source code
COPY backend/ .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -ldflags="-s -w" -o projectx main.go

# Final runtime image
FROM alpine:latest

# Install runtime dependencies
RUN apk --no-cache add ca-certificates tzdata curl

# Create non-root user
RUN addgroup -g 1001 -S projectx && \
    adduser -S -D -H -u 1001 -h /app -s /sbin/nologin -G projectx -g projectx projectx

WORKDIR /app

# Copy backend binary
COPY --from=backend-builder /app/projectx .

# Copy web assets (if they exist)
COPY web/ ./web/ 2>/dev/null || true

# Set ownership
RUN chown -R projectx:projectx /app

# Switch to non-root user
USER projectx

# Health check
HEALTHCHECK --interval=30s --timeout=10s --start-period=5s --retries=3 \
    CMD curl -f http://localhost:9000/health || exit 1

# Expose ports
EXPOSE 3000 4000 5000 6000 9000

# Default command
CMD ["./projectx"]
# Multi-stage build for Go backend
FROM golang:1.18-alpine AS backend-builder
WORKDIR /app
COPY backend/ .
RUN go mod download
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o projectx .

# Flutter web build
FROM cirrusci/flutter:stable AS web-builder
WORKDIR /app
COPY . .
RUN flutter pub get
RUN flutter build web --release

# Final runtime image
FROM alpine:latest
RUN apk --no-cache add ca-certificates
WORKDIR /root/

# Copy backend binary
COPY --from=backend-builder /app/projectx .

# Copy web assets
COPY --from=web-builder /app/build/web ./web/

# Expose ports
EXPOSE 3000 4000 5000 6000 9000

# Default command
CMD ["./projectx"]
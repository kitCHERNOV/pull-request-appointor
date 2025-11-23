# Build stage
FROM golang:1.24-alpine AS builder

WORKDIR /app

# Copy go mod files
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o pr-manager ./cmd/service

# Runtime stage
FROM alpine:latest

WORKDIR /app

## Install ca-certificates for HTTPS
#RUN apk --no-cache add ca-certificates

# Copy binary from builder
COPY --from=builder /app/pr-manager .

# Copy config directory
COPY --from=builder /app/config ./config

EXPOSE 8081

CMD ["./pr-manager"]

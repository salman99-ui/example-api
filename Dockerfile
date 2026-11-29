# Stage 1: Build
FROM golang:1.25-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build binary
RUN CGO_ENABLED=0 GOOS=linux go build -o server .

# Stage 2: Production
FROM alpine:3.23

WORKDIR /app

# Install CA certificates for HTTPS requests
RUN apk add --no-cache ca-certificates

# Copy compiled binary
COPY --from=builder /app/server .

# Expose application port
EXPOSE 3300

# Run application
CMD ["./server"]
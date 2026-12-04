# Stage 1: Build
FROM golang:1.27.4-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Compile for AMD64 Linux
ARG TARGETOS=linux
ARG TARGETARCH=amd64

# Build for the target architecture
RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} \
    go build -o main .

# Stage 2: Production
FROM alpine:3.23

WORKDIR /app

# Install CA certificates for HTTPS requests
RUN apk add --no-cache ca-certificates

# Copy compiled binary
COPY --from=builder /app/main .

# Expose application port
EXPOSE 3300

# Run application
CMD ["./main"]

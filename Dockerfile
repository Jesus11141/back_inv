FROM golang:1.24.3-alpine AS builder

# Install OpenSSL 3.x (Alpine 3.17+ includes OpenSSL 3.x by default)
RUN apk add --no-cache openssl

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o server ./cmds/server

# Runtime stage
FROM alpine:latest

# Install OpenSSL 3.x in runtime image
RUN apk add --no-cache openssl ca-certificates

WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/server .

# Copy .env.development file and rename it to .env
COPY --from=builder /app/.env.dev .env

# Ensure /tmp is writable (for temporary P12 files)
RUN chmod 1777 /tmp

EXPOSE 8080

CMD ["./server"]

# BUILD stage
FROM golang:1.27.5-alpine AS builder

# Install certificates for outbound HTTPS calls to Audd service
RUN apk add --no-cache ca-certificates

WORKDIR /src

# Download modules to local cache
COPY go.mod go.sum ./
RUN go mod download

COPY . .

# Build static binary
RUN CGO_ENABLED=0 GOOS=linux go build \
    -ldflags="-s -w" \
    -o /out/music-recognition-api \
    ./cmd/server

# Create a non-root user
RUN addgroup -S app && adduser -S -G app -u 1000 app

# FINAL stage
FROM scratch

# Copy certificates
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy files for non-root user
COPY --from=builder /etc/passwd /etc/passwd
COPY --from=builder /etc/group /etc/group

# Copy the binary
COPY --from=builder /out/music-recognition-api /music-recognition-api

# Switch to non-root user
USER 1000:1000

EXPOSE 8080

ENTRYPOINT ["/music-recognition-api"]
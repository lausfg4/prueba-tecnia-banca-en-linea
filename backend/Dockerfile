# ==========================================
# Build Stage
# ==========================================
FROM golang:alpine AS builder

WORKDIR /app

# Install git and build essentials if required for dependencies
RUN apk add --no-cache git gcc musl-dev

# Cache dependency downloads (only if go.mod/go.sum are already populated locally)
COPY go.mod go.sum* ./
RUN go mod download || true

# Copy source code and compile statically linked binary
COPY . .
RUN go get github.com/tigerbeetle/tigerbeetle-go@v0.15.4
RUN go get github.com/modelcontextprotocol/go-sdk
RUN go get github.com/go-resty/resty/v2
RUN go mod tidy
RUN CGO_ENABLED=1 GOOS=linux go build -ldflags="-w -s" -o /app/server main.go

# ==========================================
# Production Stage
# ==========================================
FROM alpine:3.19

WORKDIR /app

# Add ca-certificates for secure outbound TLS
RUN apk add --no-cache ca-certificates tzdata

# Copy binary from builder
COPY --from=builder /app/server /app/server

# Expose backend REST API port
EXPOSE 8080

# Run binary as non-root if needed, entrypoint
ENTRYPOINT ["/app/server"]

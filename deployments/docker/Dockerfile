# Multi-stage build for kube-mcp MCP server
# Stage 1: Build the Go binary
FROM golang:1.22-alpine AS builder

# Install build dependencies
RUN apk add --no-cache git ca-certificates

WORKDIR /build

# Copy go mod files
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the binary
# CGO_ENABLED=0 for static binary
# -ldflags for smaller binary size
RUN CGO_ENABLED=0 GOOS=linux go build \
    -a -installsuffix cgo \
    -ldflags="-w -s" \
    -o kube-mcp \
    ./cmd/kube-mcp

# Stage 2: Create minimal runtime image
FROM gcr.io/distroless/static-debian12:nonroot

# Copy CA certificates from builder
COPY --from=builder /etc/ssl/certs/ca-certificates.crt /etc/ssl/certs/

# Copy the binary from builder
COPY --from=builder /build/kube-mcp /usr/local/bin/kube-mcp

# Use non-root user (from distroless)
USER nonroot:nonroot

# Set default environment variables
ENV LOG_LEVEL=info \
    DEFAULT_NAMESPACE=default \
    MAX_LIST_LIMIT=100

# Run the MCP server
ENTRYPOINT ["/usr/local/bin/kube-mcp"]

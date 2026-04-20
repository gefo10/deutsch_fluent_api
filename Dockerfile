# Stage 1 — build
# Use the full Go toolchain image to compile the binary.
FROM golang:1.25-alpine AS builder

# Install git — required by some go modules that use VCS stamping.
RUN apk add --no-cache git

WORKDIR /build

# Download dependencies first so this layer is cached when only source changes.
COPY go.mod go.sum ./
RUN go mod download

# Copy source and build a statically linked binary.
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /app/server ./cmd/server

# Stage 2 — runtime
# distroless/static has no shell, no package manager, no libc — minimal attack surface.
# The binary must be statically linked (CGO_ENABLED=0 above ensures this).
FROM gcr.io/distroless/static-debian12

WORKDIR /app

# Copy only what the process needs at runtime.
COPY --from=builder /app/server ./server
COPY migrations/ ./migrations/
COPY api/openapi.yaml ./api/openapi.yaml

# Run as the non-root user provided by the distroless image (uid 65532).
USER nonroot:nonroot

EXPOSE 8080

ENTRYPOINT ["/app/server"]

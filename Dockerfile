# Stage 1: Build the Go binary
# We use the full Go image to compile our code
FROM golang:alpine AS builder

WORKDIR /app

# Copy dependency files first (Docker caches this layer)
COPY go.mod go.sum ./
RUN go mod download

# Copy source code and build
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o edgegate .

# Stage 2: Create a tiny production image
# alpine is only ~5MB compared to ~1GB for the full Go image
FROM alpine:latest

WORKDIR /app

# Copy ONLY the binary from the builder stage
COPY --from=builder /app/edgegate .
COPY --from=builder /app/config.yaml .

EXPOSE 8080

CMD ["./edgegate"]

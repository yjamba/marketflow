FROM golang:1.23-alpine AS builder

# Set working directory
WORKDIR /app

# Install git for go modules that might need it
RUN apk add --no-cache git

# Copy go.mod and go.sum first for better caching
COPY go.mod go.sum ./

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o marketflow cmd/api/main.go

# Build the generator
RUN CGO_ENABLED=0 GOOS=linux go build -a -installsuffix cgo -o generator cmd/generator/main.go

# Final stage
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

WORKDIR /root/

# Copy the binaries from builder
COPY --from=builder /app/marketflow .
COPY --from=builder /app/generator .

# Copy configuration files
COPY --from=builder /app/config/ ./config/

# Copy static files (dashboard)
COPY --from=builder /app/static/ ./static/

# Expose the default port
EXPOSE 8080

# Run the application
CMD ["./marketflow"]

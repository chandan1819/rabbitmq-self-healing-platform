FROM golang:1.21-alpine AS builder

WORKDIR /app

# Install build dependencies for Kafka client
RUN apk add --no-cache gcc musl-dev

# Copy go mod files
COPY go.mod go.sum ./
COPY ../common/go.mod ../common/
COPY ../common/ ../common/

# Download dependencies
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN CGO_ENABLED=1 GOOS=linux go build -a -installsuffix cgo -o main .

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /root/

# Copy the binary from builder stage
COPY --from=builder /app/main .

# Expose port (if needed for health checks)
EXPOSE 8080

CMD ["./main"]
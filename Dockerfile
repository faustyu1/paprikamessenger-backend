# Build Stage
FROM golang:1.23-alpine AS builder

WORKDIR /app

# Install dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy source code
COPY . .

# Build the application
RUN go build -o main .

# Run Stage
FROM alpine:latest

# Install CA certificates for HTTPS/SSL
RUN apk --no-cache add ca-certificates

WORKDIR /app

# Copy binary from builder
COPY --from=builder /app/main .
# Copy uploads directory if needed, or ensure it's created
RUN mkdir uploads

# Expose port
EXPOSE 8080

# Command to run
CMD ["./main"]

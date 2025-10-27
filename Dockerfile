# Use Go official image
FROM golang:1.24-alpine AS builder

# Install Node.js and npm
RUN apk add --no-cache nodejs npm

# Set working directory
WORKDIR /app

# Copy entire project
COPY . .

# Build frontend
WORKDIR /app/frontend
RUN npm install && npm run build

# Build backend
WORKDIR /app/backend
RUN go mod tidy && go build -o go-vue-monolith main.go

# Final stage - minimal image
FROM alpine:latest

# Install ca-certificates for HTTPS requests
RUN apk --no-cache add ca-certificates

# Create app directory
WORKDIR /root/

# Copy the binary from builder
COPY --from=builder /app/backend/go-vue-monolith .
COPY --from=builder /app/static ./static

# Expose port
EXPOSE 8080

# Command to run
CMD ["./go-vue-monolith"]
# Stage 1: Build the Go application
FROM golang:1.24-alpine AS builder

# Set the working directory
WORKDIR /app

# Copy go.mod and go.sum to download dependencies
COPY go.mod go.sum ./
RUN go mod download

# Copy the rest of the application source code
COPY . .

# Build the application
RUN CGO_ENABLED=0 GOOS=linux go build -o /ragx-server ./cmd/server

# Stage 2: Create the final lightweight image
FROM alpine:latest

# Set the working directory
WORKDIR /app

# Copy the built binary from the builder stage
COPY --from=builder /ragx-server .

# Copy the configuration file
COPY config/config.yaml ./config/config.yaml

# Expose the port the application runs on
EXPOSE 8080

# Command to run the application
CMD ["./ragx-server"]

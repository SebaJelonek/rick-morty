# STAGE 1: Build the binary
FROM golang:1.25-alpine AS builder

# Set working directory
WORKDIR /app

# Copy dependency files first to leverage Docker caching
COPY go.mod ./
# COPY go.sum ./
# (Uncomment the line above if/when you run 'go mod tidy' and generate a sum file)

RUN go mod download

# Copy the rest of the source code
COPY . .

# Build the application
# -o main: names the binary "main"
RUN go build -o main .

# STAGE 2: Create the final lightweight image
FROM alpine:latest

WORKDIR /root/

# Copy only the compiled binary from the builder stage
COPY --from=builder /app/main .

# Expose the port defined in your main.go
EXPOSE 8080

# Command to run the executable
CMD ["./main"]

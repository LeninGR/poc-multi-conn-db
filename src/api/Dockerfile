# Build stage
FROM golang:1.25-alpine AS builder

WORKDIR /build

# Install dependencies
RUN apk add --no-cache git

# Copy entire project to match module structure
COPY . .

# Build the application (module path: poc-multi-conn-db)
RUN CGO_ENABLED=0 GOOS=linux go build -o app ./src/api/

# Final stage
FROM alpine:latest

RUN apk --no-cache add ca-certificates tzdata

WORKDIR /app

# Copy binary from builder
COPY --from=builder /build/app .

# Copy config (can be overridden with volume)
COPY config.yaml .

EXPOSE 8080

CMD ["./app"]

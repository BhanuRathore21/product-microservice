# Stage 1: Build Go binary
FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o product-service .

# Stage 2: Minimal runtime image
FROM alpine:3.20
WORKDIR /app
COPY --from=builder /app/product-service .
EXPOSE 8000
CMD ["./product-service"]
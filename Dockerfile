# Build Stage
FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o server cmd/server/main.go

# Run Stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/server .
ENV APP_ENV=docker
EXPOSE 8080
CMD ["./server"]
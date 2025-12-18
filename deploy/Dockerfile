# Builder Stage
FROM golang:1.21-alpine AS builder
WORKDIR /app
RUN apk add --no-cache git
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o log-service cmd/server/main.go

# Runtime Stage
FROM alpine:latest
WORKDIR /root/
COPY --from=builder /app/log-service .
COPY --from=builder /app/db/migrations ./db/migrations
EXPOSE 8080
CMD ["./log-service"]
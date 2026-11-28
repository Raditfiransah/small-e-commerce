FROM golang:1.27.1-alpine AS builder
WORKDIR /src
COPY contracts/ contracts/
COPY services/auth-service/ services/auth-service/
WORKDIR /src/services/auth-service
RUN go mod download && go build -o /out/auth-service ./cmd
FROM alpine:latest
WORKDIR /app
COPY --from=builder /out/auth-service .
EXPOSE 8008
CMD ["./auth-service"]

FROM golang:1.27.1-alpine AS builder

WORKDIR /src

COPY contracts/ contracts/
COPY notification-service/ notification-service/

WORKDIR /src/notification-service
RUN go mod download && go build -o /out/notification-service ./cmd

FROM alpine:latest

WORKDIR /app
COPY --from=builder /out/notification-service .

EXPOSE 8003
CMD ["./notification-service"]

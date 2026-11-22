FROM golang:1.27.1-alpine AS builder

WORKDIR /src

COPY contracts/ contracts/
COPY order-service/ order-service/

WORKDIR /src/order-service
RUN go mod download && go build -o /out/order-service ./cmd

FROM alpine:latest

WORKDIR /app
COPY --from=builder /out/order-service .

EXPOSE 8001
CMD ["./order-service"]

FROM golang:1.27.1-alpine AS builder
WORKDIR /src
COPY contracts/ contracts/
COPY services/cart-service/ services/cart-service/
WORKDIR /src/services/cart-service
RUN go mod download && go build -o /out/cart-service ./cmd

FROM alpine:latest
WORKDIR /app
COPY --from=builder /out/cart-service .
EXPOSE 8005
CMD ["./cart-service"]

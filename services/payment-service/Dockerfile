FROM golang:1.27.1-alpine AS builder
WORKDIR /src
COPY contracts/ contracts/
COPY services/payment-service/ services/payment-service/
WORKDIR /src/services/payment-service
RUN go mod download && go build -o /out/payment-service ./cmd

FROM alpine:latest
WORKDIR /app
COPY --from=builder /out/payment-service .
EXPOSE 8006
CMD ["./payment-service"]

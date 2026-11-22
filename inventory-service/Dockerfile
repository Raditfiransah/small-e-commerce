FROM golang:1.27.1-alpine AS builder

WORKDIR /src

COPY contracts/ contracts/
COPY inventory-service/ inventory-service/

WORKDIR /src/inventory-service
RUN go mod download && go build -o /out/inventory-service ./cmd

FROM alpine:latest

WORKDIR /app
COPY --from=builder /out/inventory-service .

EXPOSE 8002
CMD ["./inventory-service"]

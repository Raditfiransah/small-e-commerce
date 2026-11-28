FROM golang:1.27.1-alpine AS builder
WORKDIR /src
COPY contracts/ contracts/
COPY services/catalog-service/ services/catalog-service/
WORKDIR /src/services/catalog-service
RUN go mod download && go build -o /out/catalog-service ./cmd
FROM alpine:latest
WORKDIR /app
COPY --from=builder /out/catalog-service .
EXPOSE 8004
CMD ["./catalog-service"]

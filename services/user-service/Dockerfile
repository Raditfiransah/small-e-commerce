FROM golang:1.27.1-alpine AS builder
WORKDIR /src
COPY contracts/ contracts/
COPY services/user-service/ services/user-service/
WORKDIR /src/services/user-service
RUN go mod download && go build -o /out/user-service ./cmd
FROM alpine:latest
WORKDIR /app
COPY --from=builder /out/user-service .
EXPOSE 8007
CMD ["./user-service"]

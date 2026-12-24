FROM golang:1.22-alpine AS builder
WORKDIR /app
COPY . .
RUN go build -o gateway ./cmd/main.go

FROM alpine:3.19
WORKDIR /app
COPY --from=builder /app/gateway .
EXPOSE 8080
CMD ["./gateway"]

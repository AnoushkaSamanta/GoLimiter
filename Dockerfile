FROM golang:alpine AS builder

WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o gateway_app cmd/gateway/main.go

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/gateway_app .
COPY --from=builder /app/config.yaml .

EXPOSE 8080
CMD ["./gateway_app"]

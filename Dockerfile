FROM golang:1.24-alpine AS builder

WORKDIR /app

COPY go.mod go.sum ./
RUN go mod download

COPY .. .

ENV CGO_ENABLED=0

ENV SERVER_ADDR=0.0.0.0:8076

RUN go build ./cmd/chatgptsrv/main.go

FROM alpine:3.21

WORKDIR /app

RUN apk --no-cache add ca-certificates tzdata


COPY --from=builder /app/main .
COPY cfg/local.toml cfg/local.toml

CMD ["./main"]

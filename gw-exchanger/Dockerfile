FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY ./gw-exchanger ./gw-exchanger
COPY ./proto-exchange ./proto-exchange

WORKDIR /app/gw-exchanger

RUN go mod download

RUN CGO_ENABLED=0  \
    GOOS=linux \
    go build -o /bin/exchanger ./cmd

FROM alpine:latest
COPY --from=builder /bin/exchanger /main

ENTRYPOINT ["./main"]
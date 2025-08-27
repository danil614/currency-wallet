FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY ./gw-currency-wallet ./gw-currency-wallet
COPY ./proto-exchange ./proto-exchange
COPY ./kafka-broker ./kafka-broker

WORKDIR /app/gw-currency-wallet

RUN go mod download

RUN CGO_ENABLED=0  \
    GOOS=linux  \
    go build -o /bin/currency-wallet ./cmd

FROM alpine:latest
COPY --from=builder /bin/currency-wallet /main

ENTRYPOINT ["./main"]
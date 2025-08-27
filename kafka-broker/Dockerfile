FROM golang:1.24-alpine AS builder
WORKDIR /app

COPY ./kafka-broker ./kafka-broker

WORKDIR /app/kafka-broker

RUN go mod download

RUN CGO_ENABLED=0  \
    GOOS=linux \
    go build -o /bin/kafka-broker ./cmd

FROM alpine:latest
COPY --from=builder /bin/kafka-broker /main

ENTRYPOINT ["./main"]
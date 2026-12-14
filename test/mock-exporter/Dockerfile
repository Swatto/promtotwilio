FROM golang:1.27.4-alpine3.24@sha256:70bd7ddea8b6cbe5d6943cde279d6b67feb10cc924fb9100d1d8757c1575b280 AS builder

WORKDIR /app
COPY go.mod ./
COPY main.go ./

RUN go build -o mock-exporter .

FROM alpine:3.25@sha256:69447917796609cfd4bc55d0e4989e311549510ca3c5ee4eb768e25dce5f78bc

COPY --from=builder /app/mock-exporter /mock-exporter

EXPOSE 9100

ENTRYPOINT ["/mock-exporter"]

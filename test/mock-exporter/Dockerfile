FROM golang:1.27.5-alpine3.24@sha256:b06f2e2c1335c73a9a528db388690cf5190e2d93d1352bfe962ddd2cfc21b968 AS builder

WORKDIR /app
COPY go.mod ./
COPY main.go ./

RUN go build -o mock-exporter .

FROM alpine:3.24@sha256:f59abe656b692d901e184be3445e084786602108599d2a51d229c0f5a48c71bf

COPY --from=builder /app/mock-exporter /mock-exporter

EXPOSE 9100

ENTRYPOINT ["/mock-exporter"]

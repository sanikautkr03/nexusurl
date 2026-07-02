FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY apps/gateway/go.mod ./go.mod
RUN go mod download
COPY apps/gateway .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/gateway ./cmd

FROM alpine:3.21

RUN addgroup -S nexusurl && adduser -S nexusurl -G nexusurl
USER nexusurl
COPY --from=builder /out/gateway /usr/local/bin/gateway
EXPOSE 8080
ENTRYPOINT ["/usr/local/bin/gateway"]

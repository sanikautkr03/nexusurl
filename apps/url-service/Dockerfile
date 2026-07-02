FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY apps/url-service/go.mod ./go.mod
RUN go mod download
COPY apps/url-service .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/url-service ./cmd

FROM alpine:3.21

RUN addgroup -S nexusurl && adduser -S nexusurl -G nexusurl
USER nexusurl
COPY --from=builder /out/url-service /usr/local/bin/url-service
EXPOSE 8082
ENTRYPOINT ["/usr/local/bin/url-service"]

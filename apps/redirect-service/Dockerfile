FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY apps/redirect-service/go.mod ./go.mod
RUN go mod download
COPY apps/redirect-service .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/redirect-service ./cmd

FROM alpine:3.21

RUN addgroup -S nexusurl && adduser -S nexusurl -G nexusurl
USER nexusurl
COPY --from=builder /out/redirect-service /usr/local/bin/redirect-service
EXPOSE 8083
ENTRYPOINT ["/usr/local/bin/redirect-service"]

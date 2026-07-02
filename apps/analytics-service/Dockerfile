FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY apps/analytics-service/go.mod ./go.mod
RUN go mod download
COPY apps/analytics-service .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/analytics-service ./cmd

FROM alpine:3.21

RUN addgroup -S nexusurl && adduser -S nexusurl -G nexusurl
USER nexusurl
COPY --from=builder /out/analytics-service /usr/local/bin/analytics-service
EXPOSE 8084
ENTRYPOINT ["/usr/local/bin/analytics-service"]

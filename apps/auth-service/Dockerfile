FROM golang:1.24-alpine AS builder

WORKDIR /src
COPY apps/auth-service/go.mod ./go.mod
RUN go mod download
COPY apps/auth-service .
RUN CGO_ENABLED=0 GOOS=linux go build -o /out/auth-service ./cmd

FROM alpine:3.21

RUN addgroup -S nexusurl && adduser -S nexusurl -G nexusurl
USER nexusurl
COPY --from=builder /out/auth-service /usr/local/bin/auth-service
EXPOSE 8081
ENTRYPOINT ["/usr/local/bin/auth-service"]

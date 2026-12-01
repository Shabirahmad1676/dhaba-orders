FROM golang:1.25-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY main.go ./
ARG VERSION=dev
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w -X main.Version=${VERSION}" -o /orders-api .

FROM alpine:3.21
RUN apk upgrade --no-cache && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=builder /orders-api /app/orders-api
USER 10001
EXPOSE 8080
HEALTHCHECK --interval=10s --timeout=3s --start-period=5s --retries=3 \
  CMD ["sh", "-c", "wget -qO- http://127.0.0.1:8080/health || exit 1"]
CMD ["/app/orders-api"]

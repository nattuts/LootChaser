FROM golang:1.23-alpine AS builder
WORKDIR /app

RUN apk add --no-cache curl && \
    curl -fsSL https://github.com/grpc-ecosystem/grpc-health-probe/releases/download/v0.4.35/grpc_health_probe-linux-amd64 -o /bin/grpc_health_probe && \
    chmod +x /bin/grpc_health_probe

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux go build -o /bin/collector .

FROM alpine:3.20
COPY --from=builder /bin/collector /bin/collector
COPY --from=builder /bin/grpc_health_probe /bin/grpc_health_probe
EXPOSE 9090
ENTRYPOINT ["/bin/collector"]
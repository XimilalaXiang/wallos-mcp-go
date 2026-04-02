FROM golang:1.23-alpine AS builder
WORKDIR /build
COPY go.mod ./
COPY go.sum* ./
RUN go mod download 2>/dev/null || true
COPY . .
RUN go mod tidy && CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o /wallos-mcp .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates
COPY --from=builder /wallos-mcp /usr/local/bin/wallos-mcp
ENTRYPOINT ["wallos-mcp"]

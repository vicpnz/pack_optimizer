# stage 1
FROM golang:1.23-alpine AS builder

RUN apk add --no-cache git make
WORKDIR /build
COPY go.mod go.sum* ./
RUN [ -f go.mod ] && go mod download || true
COPY . .
RUN if [ ! -f go.mod ]; then go mod init packop; fi
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -ldflags="-w -s" -o /app/server ./cmd/server;

# stage 2
FROM alpine:3.18

RUN apk add --no-cache ca-certificates tzdata
RUN addgroup -g 1000 appuser && \
    adduser -D -u 1000 -G appuser appuser

WORKDIR /app
COPY --from=builder /app/server /app/server
USER appuser
EXPOSE 8080

# Run the application
ENTRYPOINT ["/app/server"]
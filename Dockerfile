FROM golang:1.24 AS builder
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .
RUN CGO_ENABLED=0 GOOS=linux GOARCH=amd64 go build -o /bin/task-service ./cmd/server

FROM gcr.io/distroless/static-debian12
WORKDIR /app
COPY --from=builder /bin/task-service /app/task-service
COPY --from=builder /src/config /app/config
ENV CONFIG_PATH=/app/config/config.yaml
EXPOSE 8080
ENTRYPOINT ["/app/task-service"]

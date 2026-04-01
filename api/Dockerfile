FROM golang:alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/bin/api ./cmd/api
RUN CGO_ENABLED=0 go build -o /app/bin/migrate ./cmd/migrate

FROM alpine:latest
WORKDIR /app
COPY --from=builder /app/bin/api /app/api
COPY --from=builder /app/bin/migrate /app/migrate
COPY migrations /app/migrations
EXPOSE 3333
CMD ["/app/api"]

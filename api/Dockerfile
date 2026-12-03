FROM golang:1.25-alpine AS builder
WORKDIR /app
COPY go.mod go.sum ./
RUN go mod download
COPY . .
RUN CGO_ENABLED=0 go build -o /app/bin/api ./cmd/api
RUN CGO_ENABLED=0 go build -o /app/bin/migrate ./cmd/migrate

RUN CGO_ENABLED=0 go build -o /app/bin/admin ./cmd/admin

FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app
WORKDIR /app
COPY --from=builder --chown=app:app /app/bin/admin /app/admin
COPY --from=builder --chown=app:app /app/bin/api /app/api
COPY --from=builder --chown=app:app /app/bin/migrate /app/migrate
COPY --chown=app:app migrations /app/migrations
EXPOSE 3333
USER app
CMD ["/app/api"]

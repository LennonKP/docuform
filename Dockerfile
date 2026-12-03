FROM node:22-alpine AS web-builder
WORKDIR /src/web
RUN npm install --global pnpm@10.11.0
COPY web/package.json web/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm build

FROM golang:1.25-alpine AS api-builder
WORKDIR /src/api
COPY api/go.mod api/go.sum ./
RUN go mod download
COPY api/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/api ./cmd/api
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/migrate ./cmd/migrate

RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/admin ./cmd/admin

FROM alpine:3.22
RUN apk add --no-cache ca-certificates \
    && addgroup -S app \
    && adduser -S -G app app
WORKDIR /app
COPY --from=api-builder --chown=app:app /out/admin /app/admin
COPY --from=api-builder --chown=app:app /out/api /app/api
COPY --from=api-builder --chown=app:app /out/migrate /app/migrate
COPY --from=api-builder --chown=app:app /src/api/migrations /app/migrations
COPY --from=web-builder --chown=app:app /src/web/dist /app/web
ENV GO_ENV=production PORT=8080 WEB_DIR=/app/web
EXPOSE 8080
USER app
ENTRYPOINT ["/app/api"]

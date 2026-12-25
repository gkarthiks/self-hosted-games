FROM node:22-alpine AS web-builder
WORKDIR /src/web/bookbounce
COPY web/bookbounce/package*.json ./
RUN npm ci
COPY web/bookbounce/ ./
RUN npm run build

FROM golang:1.27-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/bookbounce ./cmd/bookbounce
COPY internal/games/bookbounce ./internal/games/bookbounce
COPY internal/platform ./internal/platform
COPY migrations ./migrations
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/bookbounce ./cmd/bookbounce

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=go-builder /out/bookbounce /app/bookbounce
COPY --from=web-builder /src/web/bookbounce/dist /app/web/bookbounce/dist
USER 10001
ENV PORT=8080 \
    STATIC_DIR=/app/web/bookbounce/dist
EXPOSE 8080
ENTRYPOINT ["/app/bookbounce"]

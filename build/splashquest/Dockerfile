FROM node:22-alpine AS web-builder
WORKDIR /src/web/splashquest
COPY web/splashquest/package*.json ./
RUN npm ci
COPY web/splashquest/ ./
RUN npm run build

FROM golang:1.27-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/splashquest ./cmd/splashquest
COPY internal/games/splashquest ./internal/games/splashquest
COPY internal/platform ./internal/platform
COPY migrations ./migrations
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/splashquest ./cmd/splashquest

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=go-builder /out/splashquest /app/splashquest
COPY --from=web-builder /src/web/splashquest/dist /app/web/splashquest/dist
USER 10001
ENV PORT=8080 \
    STATIC_DIR=/app/web/splashquest/dist
EXPOSE 8080
ENTRYPOINT ["/app/splashquest"]

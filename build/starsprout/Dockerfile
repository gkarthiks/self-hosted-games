FROM node:22-alpine AS web-builder
WORKDIR /src/web/starsprout
COPY web/starsprout/package*.json ./
RUN npm ci
COPY web/starsprout/ ./
RUN npm run build

FROM golang:1.27-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/starsprout ./cmd/starsprout
COPY internal/games/starsprout ./internal/games/starsprout
COPY internal/platform ./internal/platform
COPY migrations ./migrations
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/starsprout ./cmd/starsprout

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=go-builder /out/starsprout /app/starsprout
COPY --from=web-builder /src/web/starsprout/dist /app/web/starsprout/dist
USER 10001
ENV PORT=8080 \
    STATIC_DIR=/app/web/starsprout/dist
EXPOSE 8080
ENTRYPOINT ["/app/starsprout"]

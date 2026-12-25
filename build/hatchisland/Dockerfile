FROM node:22-alpine AS web-builder
WORKDIR /src/web/hatchisland
COPY web/hatchisland/package*.json ./
RUN npm ci
COPY web/hatchisland/ ./
RUN npm run build

FROM golang:1.27-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/hatchisland ./cmd/hatchisland
COPY internal/games/hatchisland ./internal/games/hatchisland
COPY internal/platform ./internal/platform
COPY migrations ./migrations
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/hatchisland ./cmd/hatchisland

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=go-builder /out/hatchisland /app/hatchisland
COPY --from=web-builder /src/web/hatchisland/dist /app/web/hatchisland/dist
USER 10001
ENV PORT=8080 \
    STATIC_DIR=/app/web/hatchisland/dist
EXPOSE 8080
ENTRYPOINT ["/app/hatchisland"]

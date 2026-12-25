# Stage 1: Build React + Tailwind PWA
FROM node:22-alpine AS web-builder
WORKDIR /src/web/munchmath
COPY web/munchmath/package*.json ./
RUN npm ci
COPY web/munchmath/ ./
RUN npm run build

# Stage 2: Build Go backend
FROM golang:1.27-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/munchmath ./cmd/munchmath
COPY internal/games/munchmath ./internal/games/munchmath
COPY internal/platform ./internal/platform
COPY migrations ./migrations
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/munchmath ./cmd/munchmath

# Stage 3: Minimal runtime
FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=go-builder /out/munchmath /app/munchmath
COPY --from=web-builder /src/web/munchmath/dist /app/web/munchmath/dist

USER 10001
ENV PORT=8080 \
    STATIC_DIR=/app/web/munchmath/dist
EXPOSE 8080
ENTRYPOINT ["/app/munchmath"]

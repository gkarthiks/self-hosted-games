FROM node:22-alpine AS web-builder
WORKDIR /src/web/gradearcade
COPY web/gradearcade/package*.json ./
RUN npm ci
COPY web/gradearcade/ ./
RUN npm run build

FROM golang:1.27-alpine AS go-builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/gradearcade ./cmd/gradearcade
COPY internal/games/gradearcade ./internal/games/gradearcade
COPY internal/platform ./internal/platform
COPY migrations ./migrations
RUN CGO_ENABLED=0 GOOS=linux go build -trimpath -ldflags="-s -w" -o /out/gradearcade ./cmd/gradearcade

FROM alpine:3.21
RUN apk add --no-cache ca-certificates tzdata \
    && adduser -D -u 10001 appuser
WORKDIR /app
COPY --from=go-builder /out/gradearcade /app/gradearcade
COPY --from=web-builder /src/web/gradearcade/dist /app/web/gradearcade/dist
USER 10001
ENV PORT=8080 \
    STATIC_DIR=/app/web/gradearcade/dist
EXPOSE 8080
ENTRYPOINT ["/app/gradearcade"]

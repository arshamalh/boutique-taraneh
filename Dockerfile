# One image: the Svelte shop is built first and embedded into the Go binary.
FROM node:24-alpine AS web
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/ ./
RUN npm run build

FROM golang:1.26-alpine AS builder
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/web/build ./web/build
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/boutique ./cmd/boutique

# Alpine rather than distroless so `kubectl cp` (needs tar) can drop an
# Instagram export onto the media volume for `boutique import-instagram`.
FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata tar \
    && adduser -D -u 10001 app \
    && mkdir -p /data/media && chown -R app /data
COPY --from=builder /out/boutique /app/boutique
COPY seed /app/seed
ENV ADDR=:8080 MEDIA_DIR=/data/media TZ=Asia/Tehran
USER 10001:10001
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/app/boutique"]

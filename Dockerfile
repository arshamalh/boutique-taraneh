# One image: the Svelte shop is built first and embedded into the Go binary.
# A static ffmpeg build (one file) converts uploaded videos and photos;
# Alpine's package would pull in a pile of codecs and X11 libraries.
FROM mwader/static-ffmpeg:7.1.1 AS ffmpeg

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

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata && adduser -D -u 10001 app
COPY --from=ffmpeg /ffmpeg /usr/local/bin/
COPY --from=builder /out/boutique /app/boutique
# Only the catalogue description: the seed photos/videos are in the bucket
# (`make seed-upload`), not in git or the image.
COPY seed/products.json /app/seed/products.json
ENV ADDR=:8080 TZ=Asia/Tehran
USER 10001:10001
WORKDIR /app
EXPOSE 8080
ENTRYPOINT ["/app/boutique"]

# Renders clips of a CS 1.6 demo to a video, headless: Chromium plays the demo on the engine
# and ffmpeg encodes it. No GPU is needed (Chromium falls back to SwiftShader).
#
#   docker build -t cs16hl-render .
#   docker run --rm -v "$HL:/hl:ro" -v "$DEMOS:/demos:ro" -v "$OUT:/out" cs16hl-render \
#     /demos/match.dem -out /out/clip.mp4 -clips 377.9-385.4

FROM node:24-bookworm-slim AS web
WORKDIR /src/frontend
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci --ignore-scripts
COPY frontend/ ./
RUN npm run build

FROM golang:1.27 AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=web /src/frontend/dist frontend/dist
RUN CGO_ENABLED=0 go build -trimpath -o /out/cs16hl ./cmd/cs16hl

FROM debian:trixie-slim
RUN apt-get update \
 && apt-get install -y --no-install-recommends chromium ffmpeg ca-certificates \
 && rm -rf /var/lib/apt/lists/*
COPY --from=build /out/cs16hl /usr/local/bin/cs16hl
ENV CS16_GAME_DIR=/hl \
    CS16_DEMO_DIR=/demos \
    CS16HL_CHROMIUM=/usr/bin/chromium \
    HOME=/tmp \
    XDG_CACHE_HOME=/cache
RUN mkdir -m 1777 /cache
VOLUME ["/cache"]
ENTRYPOINT ["cs16hl", "render", "-hl-root", "/hl"]

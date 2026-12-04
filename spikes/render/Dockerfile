# Run the capture in the official Playwright image (Chromium + deps, no GPU unless /dev/dri is passed).
FROM mcr.microsoft.com/playwright:v1.65.2-noble
WORKDIR /app
RUN apt-get update && apt-get install -y --no-install-recommends ffmpeg && rm -rf /var/lib/apt/lists/*
COPY package.json package-lock.json ./
RUN npm ci --ignore-scripts
COPY *.mjs *.js *.html docker-entry.sh ./
ENV HL_DIR=/hl PORT=8123
ENTRYPOINT ["/app/docker-entry.sh"]

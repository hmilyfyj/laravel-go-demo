# syntax=docker/dockerfile:1

FROM node:22-bookworm-slim AS frontend
WORKDIR /src

ARG VITE_REVERB_APP_KEY=laravel-go-demo-key
ARG VITE_REVERB_HOST=localhost
ARG VITE_REVERB_PORT=8080
ARG VITE_REVERB_SCHEME=http

ENV VITE_REVERB_APP_KEY=${VITE_REVERB_APP_KEY} \
    VITE_REVERB_HOST=${VITE_REVERB_HOST} \
    VITE_REVERB_PORT=${VITE_REVERB_PORT} \
    VITE_REVERB_SCHEME=${VITE_REVERB_SCHEME}

COPY package.json package-lock.json tsconfig.json vite.config.ts ./
RUN npm ci

COPY resources ./resources
COPY public ./public
RUN npm run build:ssr

FROM golang:1.27-bookworm AS backend
WORKDIR /src

ARG GOPROXY=https://proxy.golang.org,direct
ARG TARGETOS=linux
ARG TARGETARCH
ENV GOPROXY=${GOPROXY}

COPY go.mod go.sum ./
RUN go mod download

COPY main.go ./
COPY bootstrap ./bootstrap
COPY commands ./commands
COPY database ./database
COPY events ./events
COPY features ./features
COPY handlers ./handlers
COPY jobs ./jobs
COPY listeners ./listeners
COPY middleware ./middleware
COPY models ./models
COPY notifications ./notifications
COPY resources ./resources
COPY routes ./routes
COPY services ./services
COPY support ./support
COPY workflows ./workflows

RUN CGO_ENABLED=0 GOOS=${TARGETOS} GOARCH=${TARGETARCH} go build -trimpath -ldflags="-s -w" -o /out/app .

FROM debian:bookworm-slim AS runtime
WORKDIR /app

RUN apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata \
    && rm -rf /var/lib/apt/lists/* \
    && groupadd -g 10001 app \
    && useradd -u 10001 -g 10001 -M -s /usr/sbin/nologin app \
    && mkdir -p /app/data /app/storage/logs /app/storage/app/private /app/storage/app/public \
    && chown -R 10001:10001 /app

COPY --from=backend /out/app /app/app
COPY --from=frontend /src/public /app/public
COPY docker-entrypoint.sh /app/docker-entrypoint.sh

RUN chmod +x /app/app /app/docker-entrypoint.sh \
    && chown -R 10001:10001 /app/public /app/app /app/docker-entrypoint.sh

USER 10001:10001

EXPOSE 8000

ENTRYPOINT ["/app/docker-entrypoint.sh"]

FROM node:22-bookworm-slim AS ssr
WORKDIR /app

COPY --from=frontend /src/package.json ./package.json
COPY --from=frontend /src/node_modules ./node_modules
COPY --from=frontend /src/bootstrap/ssr ./bootstrap/ssr

USER node

EXPOSE 13714

CMD ["node", "bootstrap/ssr/app.js"]

# syntax=docker/dockerfile:1

FROM node:20-alpine AS web
WORKDIR /src/frontend
RUN npm install -g pnpm@10.18.1
COPY frontend/package.json frontend/pnpm-lock.yaml ./
RUN pnpm install --frozen-lockfile
COPY frontend/ ./
ARG VITE_SERVER_SIGNING_PUBLIC_KEY=""
ENV VITE_SERVER_SIGNING_PUBLIC_KEY=${VITE_SERVER_SIGNING_PUBLIC_KEY}
RUN pnpm build

FROM golang:1.26-alpine AS build
WORKDIR /src
COPY backend/go.mod backend/go.sum ./
RUN go mod download
COPY backend/ ./
COPY --from=web /src/backend/internal/webui/dist ./internal/webui/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/iquery ./cmd/iquery

FROM alpine:3.22
RUN apk add --no-cache ca-certificates tzdata \
    && addgroup -S -g 10001 iquery \
    && adduser -S -D -H -u 10001 -G iquery iquery \
    && mkdir -p /app/data \
    && chown -R iquery:iquery /app
WORKDIR /app
COPY --from=build /out/iquery /usr/local/bin/iquery
USER iquery
EXPOSE 8080
ENTRYPOINT ["iquery"]
CMD ["serve", "-config", "/app/config.yaml"]

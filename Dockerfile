# ---------- 1) Front (TypeScript / React) ----------
FROM node:24-alpine AS web
WORKDIR /web
COPY frontend/package.json frontend/package-lock.json ./
RUN npm ci
COPY frontend/ ./
RUN npm run build

# ---------- 2) Back (Go) ----------
FROM golang:1.27-alpine AS api
WORKDIR /src
COPY backend/go.mod ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/server ./cmd/server && mkdir -p /out/data

# ---------- 3) Imagen final mínima ----------
FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=api /out/server /server
COPY --from=web /web/dist /static
COPY --from=api --chown=65532:65532 /out/data /data
ENV STATIC_DIR=/static \
    PORT=8080 \
    HOST=0.0.0.0 \
    DATA_FILE=/data/matriz.json
VOLUME ["/data"]
EXPOSE 8080
ENTRYPOINT ["/server"]

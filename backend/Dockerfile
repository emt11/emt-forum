FROM golang:1.26-bookworm AS build
WORKDIR /src
COPY backend/go.* ./
RUN go mod download
COPY backend/ ./
RUN CGO_ENABLED=0 go build -tags=nomsgpack -trimpath -o /out/ ./cmd/...

FROM debian:bookworm-slim
RUN apt-get update && apt-get install -y --no-install-recommends ca-certificates ffmpeg libvips-tools && rm -rf /var/lib/apt/lists/* \
  && useradd --uid 10001 -M emt && mkdir -p /data && chown emt /data
WORKDIR /app
COPY --from=build /out/ /app/
COPY frontend/public/art/*.webp /app/art/
COPY docs/openapi.yaml /app/
USER emt
EXPOSE 8080
CMD ["/app/server"]

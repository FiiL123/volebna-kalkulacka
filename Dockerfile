FROM --platform=$BUILDPLATFORM node:24-bookworm-slim AS frontend
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci
COPY web/index.html web/tsconfig.json web/vite.config.ts ./
COPY web/src/ ./src/
COPY testdata/scoring-cases.json ../testdata/scoring-cases.json
RUN npm run build

FROM --platform=$BUILDPLATFORM golang:1.26-bookworm AS backend
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY cmd/ ./cmd/
COPY internal/ ./internal/
ARG TARGETOS
ARG TARGETARCH
RUN mkdir -p /out/state \
    && CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -trimpath -o /out/pilot ./cmd/pilot

FROM alpine:3.24
WORKDIR /app
COPY --from=backend --chown=10001:10001 /out/state/ /var/lib/pilot/
COPY --from=backend /out/pilot /usr/local/bin/pilot
COPY --from=frontend /src/web/dist/ ./web/dist/
COPY data/ ./data/
USER 10001:10001
EXPOSE 3000
ENTRYPOINT ["/usr/local/bin/pilot"]
CMD ["-addr", "0.0.0.0:3000", "-db", "/var/lib/pilot/pilot.sqlite"]

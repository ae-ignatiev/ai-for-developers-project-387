# Use the same pinned base images for local and Render builds.
ARG NODE_IMAGE=node:26.15.0-bookworm-slim@sha256:4a5807762790d6e489c993634938788d597859e636be4c5219f4f3690119ba2f
ARG GO_IMAGE=golang:1.27.5-bookworm@sha256:d4287285014a0f2664e06158c254c19ac707abbdc2120e66cf6a5b6b6d29ed8f
FROM ${NODE_IMAGE} AS frontend
WORKDIR /app
COPY package.json package-lock.json ./
RUN npm ci --ignore-scripts
COPY tsconfig.json vite.config.ts playwright.config.ts tspconfig.yaml ./
COPY api ./api
COPY web ./web
COPY scripts/generate.sh ./scripts/generate.sh
RUN npm run generate && npm run build

FROM ${GO_IMAGE} AS backend
WORKDIR /app
COPY go.* ./
COPY cmd ./cmd
COPY internal ./internal
COPY --from=frontend /app/internal/webui/dist ./internal/webui/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /registratura ./cmd/registratura

FROM scratch
COPY --from=backend /registratura /registratura
USER 65532:65532
EXPOSE 8080
ENTRYPOINT ["/registratura"]

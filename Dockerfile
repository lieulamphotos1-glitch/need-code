# Stage 1: Build offline SPA bundle with Vite + pnpm
FROM node:22-bookworm-slim AS web-builder
WORKDIR /src/web
RUN npm install -g pnpm@12.21.0
COPY web/package.json web/pnpm-lock.yaml web/pnpm-workspace.yaml ./
RUN pnpm install --frozen-lockfile
COPY web/ ./
RUN pnpm exec tsc --noEmit && pnpm build

# Stage 2: Build single Go 1.27 binary with embedded SPA and pinned gopls@v0.24.0
FROM golang:1.27-bookworm AS go-builder
WORKDIR /src
RUN go install golang.org/x/tools/gopls@v0.24.0
COPY go.mod go.sum ./
COPY content/go.mod ./content/go.mod
RUN go mod download
COPY . ./
COPY --from=web-builder /src/web/dist ./web/dist
RUN go build -tags embedweb -o /out/needcode ./cmd/needcode

# Stage 3: Concrete Linux runtime with Go 1.27, gcc (-race), gopls@v0.24.0, TZ, and pre-warmed GOCACHE outside /data
FROM golang:1.27-bookworm
WORKDIR /app
RUN useradd -m -u 1000 -s /bin/bash needcode \
    && mkdir -p /data /opt/needcode/gocache /app/content \
    && chown -R needcode:needcode /data /opt/needcode /app

COPY --from=go-builder /out/needcode /usr/local/bin/needcode
COPY --from=go-builder /go/bin/gopls /usr/local/bin/gopls
COPY --chown=needcode:needcode content/ /app/content/

ENV TZ=Asia/Ho_Chi_Minh \
    BIND_ADDR=0.0.0.0:3333 \
    DATA_DIR=/data \
    CONTENT_DIR=/app/content \
    GOCACHE=/opt/needcode/gocache \
    GOTOOLCHAIN=local \
    GOPROXY=off \
    GOWORK=off

USER needcode
RUN go -C /app/content test ./ds ./testkit ./trace ./manifest

EXPOSE 3333
ENTRYPOINT ["/usr/local/bin/needcode"]

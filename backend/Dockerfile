# Build context: repo root (kkcore vendored in third_party/)
# Image: kevin197011/kkelk
FROM node:26-alpine AS frontend
WORKDIR /fe
COPY frontend/package.json ./
RUN npm install
COPY frontend/ .
COPY third_party/kkcore/web /third_party/kkcore/web
RUN npx vite build --outDir /out --emptyOutDir

FROM golang:1.27-alpine AS builder
WORKDIR /src
ENV GOTOOLCHAIN=auto
# Skip proxy.golang.org. Fetch modules from their origin (go.googlesource.com / GitHub).
ENV GOPROXY=direct
RUN apk add --no-cache git
COPY third_party/kkcore/go /third_party/kkcore/go
COPY backend/go.mod backend/go.sum* ./
RUN go mod download
COPY backend/ .
COPY --from=frontend /out/ ./cmd/kkelk/static/
RUN CGO_ENABLED=0 go build -buildvcs=false -o /kkelk ./cmd/kkelk

COPY third_party/writeversion /tmp/writeversion-src
RUN cd /tmp/writeversion-src && CGO_ENABLED=0 go build -o /writeversion .

FROM alpine:3.21
RUN apk add --no-cache ca-certificates wget tzdata \
    && adduser -D -u 1000 kkelk
WORKDIR /app
ENV TZ=UTC
COPY --from=builder /kkelk /app/kkelk
# Public GET /version reads this file (docs/API.md).
COPY --from=builder /writeversion /tmp/writeversion
ARG PRODUCT=kkelk
ARG GIT_COMMIT=unknown
ARG GIT_VERSION=dev
ARG BUILT_AT=
RUN PRODUCT="$PRODUCT" GIT_COMMIT="$GIT_COMMIT" GIT_VERSION="$GIT_VERSION" BUILT_AT="$BUILT_AT" \
    /tmp/writeversion /app/version.json && rm /tmp/writeversion
USER kkelk
EXPOSE 8080
ENTRYPOINT ["/app/kkelk"]

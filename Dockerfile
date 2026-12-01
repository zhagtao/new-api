# syntax=docker/dockerfile:1

FROM --platform=$BUILDPLATFORM oven/bun:1.4.4@sha256:1d22548f177f4ff38e0c15baa3c2c46c6c2060ba2d1bc573bb4720b407548f1d AS web-builder

WORKDIR /build/web
COPY web/package.json web/bun.lock ./
RUN --mount=type=cache,id=newapi-bun-cache,target=/root/.bun/install/cache \
    bun install --frozen-lockfile

COPY ./web ./
COPY ./VERSION /build/VERSION
RUN --mount=type=cache,id=newapi-rsbuild-cache,target=/build/web/node_modules/.cache \
    DISABLE_ESLINT_PLUGIN='true' VITE_REACT_APP_VERSION=$(cat /build/VERSION) bun run build

FROM nginx:1.27-alpine AS web
COPY web/nginx.conf /etc/nginx/conf.d/default.conf
COPY --from=web-builder /build/web/dist /usr/share/nginx/html
EXPOSE 80

FROM --platform=$BUILDPLATFORM golang:1.26.10-alpine@sha256:9ce231b28998b32e116927c61aa5c406183061d4f3f2d61b292c88e7f6bdf7ca AS go-base
ENV GO111MODULE=on CGO_ENABLED=0 GOWORK=off
ENV GOEXPERIMENT=greenteagc

ARG TARGETOS
ARG TARGETARCH
ENV GOOS=${TARGETOS:-linux} GOARCH=${TARGETARCH:-amd64}

WORKDIR /build

COPY go.mod go.sum ./
# relaykit, tokenkit and pluginkit are local submodules referenced via replace;
# their go.mod/go.sum files must be present for go mod download to resolve the
# main module graph without busting cache on source edits.
COPY relaykit/go.mod relaykit/go.sum ./relaykit/
COPY tokenkit/go.mod tokenkit/go.sum ./tokenkit/
COPY pluginkit/go.mod pluginkit/go.sum ./pluginkit/
RUN --mount=type=cache,id=newapi-gomod,target=/go/pkg/mod \
    go mod download

# Copy Go source trees explicitly so frontend/docs edits never invalidate Go build layers.
COPY VERSION ./
COPY cmd ./cmd
COPY common ./common
COPY constant ./constant
COPY controller ./controller
COPY dto ./dto
COPY i18n ./i18n
COPY internal ./internal
COPY logger ./logger
COPY middleware ./middleware
COPY model ./model
COPY oauth ./oauth
COPY pkg ./pkg
COPY pluginkit ./pluginkit
COPY plugins ./plugins
COPY relay ./relay
COPY relaykit ./relaykit
COPY router ./router
COPY service ./service
COPY setting ./setting
COPY tokenkit ./tokenkit
COPY types ./types

FROM go-base AS data-plane-builder
RUN --mount=type=cache,id=newapi-gomod,target=/go/pkg/mod \
    --mount=type=cache,id=newapi-gobuild,target=/root/.cache/go-build \
    go build -pgo="$(go list -m -f '{{.Dir}}' github.com/MoeForge/moejs)/default.pgo" \
    -ldflags "-s -w -X 'github.com/QuantumNous/new-api/common.Version=$(cat VERSION)'" \
    -o new-api-data ./cmd/data-plane

FROM go-base AS control-plane-builder
RUN --mount=type=cache,id=newapi-gomod,target=/go/pkg/mod \
    --mount=type=cache,id=newapi-gobuild,target=/root/.cache/go-build \
    go build -pgo="$(go list -m -f '{{.Dir}}' github.com/MoeForge/moejs)/default.pgo" \
    -ldflags "-s -w -X 'github.com/QuantumNous/new-api/common.Version=$(cat VERSION)'" \
    -o new-api-control ./cmd/control-plane

FROM debian:bookworm-slim@sha256:f06537653ac770703bc45b4b113475bd402f451e85223f0f2837acbf89ab020a AS runtime-base
RUN rm -f /etc/apt/apt.conf.d/docker-clean \
    && echo 'Binary::apt::APT::Keep-Downloaded-Packages "true";' > /etc/apt/apt.conf.d/keep-cache
RUN --mount=type=cache,id=newapi-apt-cache,target=/var/cache/apt,sharing=locked \
    --mount=type=cache,id=newapi-apt-lists,target=/var/lib/apt/lists,sharing=locked \
    apt-get update \
    && apt-get install -y --no-install-recommends ca-certificates tzdata libasan8 wget \
    && update-ca-certificates
COPY LICENSE NOTICE THIRD-PARTY-LICENSES.md /licenses/
WORKDIR /data

FROM runtime-base AS data-plane
COPY --from=data-plane-builder /build/new-api-data /
EXPOSE 3001
ENTRYPOINT ["/new-api-data"]

FROM runtime-base AS control-plane
COPY --from=control-plane-builder /build/new-api-control /
EXPOSE 3000
ENTRYPOINT ["/new-api-control"]

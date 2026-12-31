# syntax=docker/dockerfile:1.3

## Base

# Keep in step with the go directive in go.mod and the go version in mise.toml; the weekly devex dependency upgrade
# moves all three. The golang images set GOTOOLCHAIN=local, so a go.mod version above this tag fails the build.
ARG GO_IMAGE_TAG=1.27.5-alpine3.24
FROM --platform=$BUILDPLATFORM golang:${GO_IMAGE_TAG} as base

WORKDIR /service

## Builder

FROM base as builder

COPY go.mod go.sum ./

RUN go mod download

# SERVICE_NAME is the directory under cmd/ to build.
ARG SERVICE_NAME
ARG TARGETOS
ARG TARGETARCH

RUN --mount=target=. \
    --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 GOOS=$TARGETOS GOARCH=$TARGETARCH go build -buildvcs=false -o /build/app /service/cmd/${SERVICE_NAME}

## Final

FROM gcr.io/distroless/static-debian12 as final

ARG VERSION
ENV VERSION=${VERSION}

COPY --from=builder /build/app /usr/bin/app
COPY frontend/assets frontend/assets

ENTRYPOINT ["app"]

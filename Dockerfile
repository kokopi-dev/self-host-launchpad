# syntax=docker/dockerfile:1.7
FROM golang:1.27-alpine AS build

WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod \
    go mod download \
    && go install github.com/a-h/templ/cmd/templ@v0.3.1020

COPY . .
RUN --mount=type=cache,target=/go/pkg/mod \
    --mount=type=cache,target=/root/.cache/go-build \
    templ generate \
    && CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/launchpad ./cmd/launchpad

FROM alpine:3.22

RUN apk add --no-cache openssh-client openssh-keygen

WORKDIR /app
COPY --from=build /out/launchpad /app/launchpad

EXPOSE 8080

ENTRYPOINT ["/app/launchpad"]

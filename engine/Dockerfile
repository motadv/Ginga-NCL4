FROM golang:1.25 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -o /out/ncl-engine ./cmd/ncl-engine

FROM scratch
WORKDIR /app

COPY config.yaml ./config.yaml
COPY --from=build /out/ncl-engine /app/ncl-engine

ENTRYPOINT ["/app/ncl-engine"]

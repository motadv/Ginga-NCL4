FROM golang:1.25 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN --mount=type=cache,target=/go/pkg/mod go mod download

COPY . .

RUN --mount=type=cache,target=/go/pkg/mod --mount=type=cache,target=/root/.cache/go-build \
	CGO_ENABLED=0 go build -o /out/ncl-launch ./cmd/ncl-launch

FROM scratch
COPY --from=build /out/ncl-launch /ncl-launch

ENV LAUNCHER_ADDR=:7858 BUNDLE_ROOTS=/apps,/e2e-apps
EXPOSE 7858

ENTRYPOINT ["/ncl-launch"]
CMD ["serve"]

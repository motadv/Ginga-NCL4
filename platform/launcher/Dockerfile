FROM golang:1.25 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /out/ncl-launch ./cmd/ncl-launch

FROM scratch
COPY --from=build /out/ncl-launch /ncl-launch

ENV LAUNCHER_ADDR=:7858 BUNDLE_ROOTS=/apps,/e2e-apps
EXPOSE 7858

ENTRYPOINT ["/ncl-launch"]
CMD ["serve"]

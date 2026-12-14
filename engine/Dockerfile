FROM golang:1.25 AS build
WORKDIR /src

COPY go.mod go.sum ./
RUN go mod download

COPY . .

RUN CGO_ENABLED=0 go build -o /out/ncl-engine ./cmd/ncl-engine

FROM scratch
WORKDIR /app

COPY config.yaml ./config.yaml
COPY --from=build /out/ncl-engine /app/ncl-engine

ENTRYPOINT ["/app/ncl-engine"]

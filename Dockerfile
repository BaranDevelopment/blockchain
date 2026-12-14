
FROM golang:1.27.0-bookworm AS build

WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download

COPY cmd ./cmd
COPY internal ./internal
COPY pkg ./pkg
RUN CGO_ENABLED=0 go build -mod=readonly -trimpath -o /out/ ./cmd/bootstrap ./cmd/node ./cmd/cli

FROM debian:bookworm-slim

COPY --from=build /out/ /usr/local/bin/
CMD ["/usr/local/bin/node"]

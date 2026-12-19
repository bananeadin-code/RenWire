ARG GO_VERSION=1.24.4

FROM golang:${GO_VERSION}-bookworm AS build
WORKDIR /src
COPY go.mod ./
RUN go mod download
COPY . .
RUN --mount=type=cache,target=/root/.cache/go-build \
    CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /out/renwire-brain ./cmd/renwire-brain

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /out/renwire-brain /usr/local/bin/renwire-brain
ENV RENWIRE_INGEST_ADDR=0.0.0.0:7070 \
    RENWIRE_HTTP_ADDR=0.0.0.0:8080
EXPOSE 7070 8080
ENTRYPOINT ["/usr/local/bin/renwire-brain"]
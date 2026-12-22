ARG RUST_VERSION=1.100.1

FROM rust:${RUST_VERSION}-slim-bookworm AS build
ARG TARGETARCH
WORKDIR /src
RUN case "$TARGETARCH" in \
      amd64) echo x86_64-unknown-linux-musl > /rust-target ;; \
      arm64) echo aarch64-unknown-linux-musl > /rust-target ;; \
      *) echo "unsupported architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac \
    && rustup target add "$(cat /rust-target)"
COPY Cargo.toml Cargo.lock ./
COPY src ./src
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/src/target \
    cargo build --release --locked --target "$(cat /rust-target)" \
    && cp "target/$(cat /rust-target)/release/renwire-sensor" /usr/local/bin/renwire-sensor

FROM gcr.io/distroless/static-debian12:nonroot
COPY --from=build /usr/local/bin/renwire-sensor /usr/local/bin/renwire-sensor
ENTRYPOINT ["/usr/local/bin/renwire-sensor"]
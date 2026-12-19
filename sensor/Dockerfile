ARG RUST_VERSION=1.100.1

FROM rust:${RUST_VERSION}-slim-bookworm AS build
WORKDIR /src
COPY Cargo.toml Cargo.lock ./
COPY src ./src
RUN --mount=type=cache,target=/usr/local/cargo/registry \
    --mount=type=cache,target=/src/target \
    cargo build --release --locked \
    && cp target/release/renwire-sensor /usr/local/bin/renwire-sensor

FROM gcr.io/distroless/cc-debian12:nonroot
COPY --from=build /usr/local/bin/renwire-sensor /usr/local/bin/renwire-sensor
ENTRYPOINT ["/usr/local/bin/renwire-sensor"]
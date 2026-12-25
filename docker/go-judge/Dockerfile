FROM criyle/go-judge@sha256:f364e32903a4ed8fb8cfb7cc365a8513ac5e7edafa864c34eff94e0ff9e26874 AS executor
FROM golang:1.27.3-trixie AS go-toolchain

# Keep this seed read-only to code in the execution sandbox.
RUN CGO_ENABLED=0 GOENV=off GO111MODULE=off GOTOOLCHAIN=local GOPROXY=off GOSUMDB=off \
    GOCACHE=/go-cache-seed go build -p 2 bufio encoding/json fmt io math sort strconv strings \
    && chmod -R a+rX /go-cache-seed

FROM debian:stable-slim

RUN apt-get update && apt-get install -y --no-install-recommends python3 \
    && rm -rf /var/lib/apt/lists/*

COPY --from=go-toolchain /usr/local/go /usr/local/go
COPY --from=go-toolchain /go-cache-seed /usr/local/share/leetgo-go-cache
COPY go-build.sh /usr/local/bin/leetgo-go-build

WORKDIR /opt
COPY --from=executor /opt/go-judge /opt/mount.yaml ./
ENTRYPOINT ["/opt/go-judge"]

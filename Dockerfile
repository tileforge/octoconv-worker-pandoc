FROM --platform=$BUILDPLATFORM golang:1.27.3-bookworm AS toolchain

# Upstream static releases embed the templates used by sandboxed writers.
# Check the archive for the requested target, even during a cross-build.
FROM toolchain AS pandoc
ARG TARGETARCH
RUN set -eu; \
    version=3.15; \
    case "$TARGETARCH" in \
      amd64) digest=b1b952cf00581713d9141f571b1855bc40fc766061ea97e51bba6f48efa0ddac ;; \
      arm64) digest=715e5137b7594c243c4f5462ebae6d62d9d3f5bfa826f4ae833ade5e40a07052 ;; \
      *) echo "Unsupported Pandoc architecture: $TARGETARCH" >&2; exit 1 ;; \
    esac; \
    curl -fsSL --retry 4 --proto '=https' --proto-redir '=https' \
      "https://github.com/jgm/pandoc/releases/download/$version/pandoc-$version-linux-$TARGETARCH.tar.gz" -o /tmp/pandoc.tar.gz; \
    echo "$digest  /tmp/pandoc.tar.gz" | sha256sum -c -; \
    tar -xzf /tmp/pandoc.tar.gz --strip-components=2 -C /usr/local/bin "pandoc-$version/bin/pandoc"

FROM toolchain AS build
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
ARG TARGETARCH
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go build -o /out/pandoc-worker ./cmd/pandoc-worker

FROM debian:bookworm-slim AS runtime
RUN apt-get update \
 && apt-get install -y --no-install-recommends \
      ca-certificates \
      weasyprint \
      poppler-utils \
      fonts-dejavu-core \
 && rm -rf /var/lib/apt/lists/*
COPY --from=pandoc /usr/local/bin/pandoc /usr/local/bin/pandoc
USER nobody
RUN printf '# OctoConv\n' | pandoc --sandbox --standalone -f markdown -t docx -o - >/dev/null

FROM build AS test-build
RUN CGO_ENABLED=0 GOARCH=$TARGETARCH go test -tags=integration -c -o /out/pandoc.test ./internal/convert

FROM runtime AS integration
COPY --from=test-build /out/pandoc.test /usr/local/bin/pandoc.test
ENTRYPOINT ["/usr/local/bin/pandoc.test", "-test.v", "-test.run", "^TestPandocImage$"]

FROM runtime AS worker
COPY --from=build /out/pandoc-worker /usr/local/bin/pandoc-worker
ENTRYPOINT ["/usr/local/bin/pandoc-worker"]

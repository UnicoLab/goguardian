# Review/pin image digests before production; no candidate dependencies installed.
ARG GO_IMAGE=golang:1.26-bookworm
ARG RUNTIME_IMAGE=node:22-bookworm-slim
FROM ${GO_IMAGE} AS builder
WORKDIR /src
COPY go.mod go.sum ./
COPY cmd/ cmd/
COPY internal/ internal/
RUN CGO_ENABLED=0 go build -trimpath -o /guardgo ./cmd/guardgo
FROM ${RUNTIME_IMAGE} AS polyglot
RUN apt-get update && apt-get install -y --no-install-recommends git python3 ca-certificates \
 && rm -rf /var/lib/apt/lists/* \
 && npm install --global --ignore-scripts typescript@5.8.3 \
 && git config --system --add safe.directory /workspace
ENV GUARDGO_TYPESCRIPT=/usr/local/lib/node_modules/typescript/lib/typescript.js
COPY --from=builder /guardgo /usr/local/bin/guardgo
COPY LICENSE packaging/THIRD_PARTY_NOTICES.txt /usr/local/share/doc/goguardian/
WORKDIR /workspace
USER 10001:10001
ENTRYPOINT ["/usr/local/bin/guardgo"]

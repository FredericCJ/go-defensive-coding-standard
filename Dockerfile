# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
# Linux/amd64 reference runner. Only the tool lock and analyzer enter the build.
ARG GO_VERSION=1.27.5
FROM golang:1.26.12-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9 AS go1.26.12
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS go1.27.5
FROM go1.26.12 AS imports26
ENV GOTOOLCHAIN=local
COPY tools/toolchain.json /tmp/toolchain.json
RUN set -eu; \
    version=$(python3 -c 'import json; print(json.load(open("/tmp/toolchain.json"))["goimports"])'); \
    GOBIN=/opt/bin go install golang.org/x/tools/cmd/goimports@"$version"

FROM go1.27.5 AS tools
ENV GOTOOLCHAIN=local
COPY tools/toolchain.json /tmp/toolchain.json
RUN set -eu; \
    pin() { python3 -c 'import json,sys; print(json.load(open("/tmp/toolchain.json"))[sys.argv[1]])' "$1"; }; \
    test "$(go env GOARCH)" = amd64; \
    version=$(pin golangci-lint); \
    archive="golangci-lint-$version-linux-amd64"; \
    curl --retry 3 -fsSL "https://github.com/golangci/golangci-lint/releases/download/v$version/$archive.tar.gz" -o /tmp/lint.tar.gz; \
    echo "$(pin golangci-lint-linux-amd64-sha256)  /tmp/lint.tar.gz" | sha256sum -c -; \
    mkdir /opt/bin; \
    tar -xzf /tmp/lint.tar.gz -C /opt/bin --strip-components=1 "$archive/golangci-lint"; \
    curl --retry 3 -fsSL https://files.pythonhosted.org/packages/96/fd/a40c621ff207f3ce8e484aa0fc8ba4eb6e3ecf52e15b42ba764b457a9550/editorconfig-0.17.1-py3-none-any.whl -o /opt/editorconfig.whl; \
    echo '1eda9c2c0db8c16dbd50111b710572a5e6de934e39772de1959d41f64fc17c82  /opt/editorconfig.whl' | sha256sum -c -; \
    GOBIN=/opt/bin go install golang.org/x/tools/cmd/goimports@"$(pin goimports)"; \
    mv /opt/bin/goimports /opt/bin/goimports1.27; \
    GOBIN=/opt/bin go install golang.org/x/vuln/cmd/govulncheck@"$(pin govulncheck)"; \
    go version -m /opt/bin/govulncheck | grep -F "$(pin govulncheck-module-sum)"

COPY tools/gdcscheck.go.in /tmp/analyzer/main.go
RUN cd /tmp/analyzer && test -z "$(gofmt -l main.go)" && go mod init gdcs.local/check && \
    go get golang.org/x/tools/go/analysis/singlechecker@$(python3 -c 'import json; print(json.load(open("/tmp/toolchain.json"))["goimports"])') && \
    go mod verify && go build -trimpath -o /opt/bin/gdcscheck .

FROM go${GO_VERSION}
COPY --from=tools /opt /opt
# A newer compiler may build an older module. Keep its canonical formatter.
COPY --from=imports26 /opt/bin/goimports /opt/bin/goimports1.26
COPY --from=go1.26.12 /usr/local/go/bin/gofmt /opt/bin/gofmt1.26
ENV GOTOOLCHAIN=local GOENV=off CGO_ENABLED=1 HOME=/tmp/home GOPATH=/tmp/go \
    PATH="/opt/bin:${PATH}" PYTHONPATH=/opt/editorconfig.whl PYTHONDONTWRITEBYTECODE=1
RUN git config --system --add safe.directory /src
WORKDIR /src
RUN groupadd --gid 10001 gdcs && useradd --uid 10001 --gid 10001 --no-create-home --home-dir /tmp/home --shell /usr/sbin/nologin gdcs
USER 10001:10001
CMD ["python3", "tools/check-go.py"]

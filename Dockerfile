# SPDX-FileCopyrightText: 2026 FredericCJ
# SPDX-License-Identifier: MPL-2.0
# Linux/amd64 reference runner. Build from the verified kit outside the project.
ARG GO_VERSION=1.27.5
FROM golang:1.26.12-trixie@sha256:d4ca7b1da911392371dfaa6475e733b7a6426da36ab8d28ccc7b0899c8191cf9 AS go1.26.12
FROM golang:1.27.5-trixie@sha256:0927a69e8e51ee2a7c8a9eebd81faf0dc9b363f3192a7e84f8c9b41635565f3c AS go1.27.5

FROM go1.26.12 AS imports26
ENV GOTOOLCHAIN=local
RUN GOBIN=/opt/bin go install golang.org/x/tools/cmd/goimports@v0.54.0

FROM go1.27.5 AS tools
ENV GOTOOLCHAIN=local
ADD --checksum=sha256:9bb2f6f4a1d527a30f4dbf185efcb6435e86578f3bef62eb0a476467ca15e758 https://github.com/golangci/golangci-lint/releases/download/v2.16.0/golangci-lint-2.16.0-linux-amd64.tar.gz /tmp/lint.tar.gz
RUN mkdir -p /opt/bin && tar -xzf /tmp/lint.tar.gz -C /opt/bin --strip-components=1 golangci-lint-2.16.0-linux-amd64/golangci-lint
RUN GOBIN=/opt/bin go install golang.org/x/tools/cmd/goimports@v0.54.0 && mv /opt/bin/goimports /opt/bin/goimports1.27
RUN GOBIN=/opt/bin go install golang.org/x/vuln/cmd/govulncheck@v1.11.0

FROM go${GO_VERSION}
COPY --from=tools /opt /opt
COPY --from=imports26 /opt/bin/goimports /opt/bin/goimports1.26
COPY --from=go1.26.12 /usr/local/go/bin/gofmt /opt/bin/gofmt1.26
COPY --from=go1.27.5 /usr/local/go/bin/gofmt /opt/bin/gofmt1.27
ENV GOTOOLCHAIN=local GOENV=off CGO_ENABLED=1 HOME=/tmp/home GOPATH=/tmp/go \
    GDCS_HOME=/opt/gdcs PATH="/opt/bin:${PATH}"
RUN git config --system --add safe.directory /src
WORKDIR /src
RUN groupadd --gid 10001 gdcs && useradd --uid 10001 --gid 10001 --no-create-home --home-dir /tmp/home --shell /usr/sbin/nologin gdcs
COPY --chmod=0755 bin/gdcs bin/gdcscheck /opt/bin/
COPY --chmod=0644 tools/toolchain.json /opt/gdcs/tools/
COPY --chmod=0644 docs/directives.json /opt/gdcs/docs/
COPY --chmod=0644 standard/controls.json /opt/gdcs/standard/
RUN chmod 0755 /opt/gdcs /opt/gdcs/docs /opt/gdcs/tools /opt/gdcs/standard
USER 10001:10001
CMD ["gdcs", "check"]

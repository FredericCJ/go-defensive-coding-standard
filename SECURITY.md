<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Reporting a vulnerability

Use [private reporting](https://github.com/FredericCJ/go-defensive-coding-standard/security/advisories/new)
for findings affecting the current stable release. Include the version,
platform, expected behavior, observed impact and a minimal sanitized example.
Do not post credentials, private source or sensitive scanner output.
Confirmed fixes receive a new version and a changelog entry.

The checker runs project-controlled code. Use a disposable, unprivileged
worker with no secrets or Docker socket mounted inside the test container.
Limit networking to approved dependency and vulnerability services. Validate
checksums and attestations before executing downloaded tools.

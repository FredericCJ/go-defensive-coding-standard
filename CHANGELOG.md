<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Changelog

All notable changes appear here. This project follows
[Keep a Changelog](https://keepachangelog.com/en/1.1.0/)
and [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

## [3.0.0-rc.1] - 2026-12-16

### Added

- Added the memory chapter, service and supply-chain requirements, and a
  crosswalk covering 465 C provisions with 18 open gaps.
- Added profiles, evidence packets, typed package checks, workload limits
  and separate ASVS, OSPS and SLSA gap reports.
- Added Docker experiments B13–B24, migration and enforcement matrices,
  measurement logs and versioned preview pages.

### Changed

- Extended the register schema with applicability, risk and analysis fields.
  Retained all 120 identifiers and updated DEP-01 for the additional analyzer.
- Preserved v2.0.1 as the default handbook while the candidate is reviewed.
- Isolated the private reference directory from repository Docker jobs.

## [2.0.1] - 2026-12-16

### Added

- Introduced GigaGopher as the GDCS mascot in the README, on the homepage and on both PDF covers.
- Published the SVG master and lossless PNG, WebP and JPEG XL exports with a reproducible rendering script.

### Changed

- Preserved the 2.0.0 Pages archive alongside the new edition. The directives,
  checking profile and experimental results are unchanged.

## [2.0.0] - 2026-12-16

First stable publication. The supplied revision 2.0 was a draft.

### Added

- Versioned directive schema, examples, rationales and verification boundaries.
- Reproducible Go 1.26.12 and 1.27.5 Docker tests, study projects and validation records.
- GitHub and GitLab adoption templates, Pages reference and release bundles.
- Signed history, protected branches, MPL-2.0 licensing, SBOM and release attestations.

### Changed

- Consolidated directive maintenance into a single register while retaining CSV export.
- Selected formatters by module language and distinguished static findings from review evidence.
- Made deviation approval mandatory under GOV-02 and classified DAT-06 and NET-04 as partially checked.

### Fixed

- Corrected the Revive defer configuration rejected by the actual linter.
- Removed the single-toolchain gate and isolated import formatting from compiler-version drift.
- Bounded the concurrency example and tightened diagnostic and scanner checks.

[Unreleased]: https://github.com/FredericCJ/go-defensive-coding-standard/compare/v3.0.0-rc.1...HEAD
[3.0.0-rc.1]: https://github.com/FredericCJ/go-defensive-coding-standard/releases/tag/v3.0.0-rc.1
[2.0.1]: https://github.com/FredericCJ/go-defensive-coding-standard/releases/tag/v2.0.1
[2.0.0]: https://github.com/FredericCJ/go-defensive-coding-standard/releases/tag/v2.0.0

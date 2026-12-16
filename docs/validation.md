<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Validation and experiment notes

**Edition 2.0.0 · 16 December 2026 · Linux amd64**

## Hypotheses

1. The direct controls reject malformed inputs and accept conforming pairs.
2. The configured analyzers flag the specified defect patterns without unexplained findings in the corrected samples.
3. Both compilers accept the supported language combinations with stable, module-specific formatting.
4. Narrow restrictions distinguish disallowed constructs from ordinary Go alternatives.
5. A runtime contract test can catch a behavior that passes the static profile.
6. Tool or service failure prevents a successful conformity report.
7. An adopter can reconstruct the checking environment from the release bundles.

## Baseline

The original draft at commit `9f325c51ed40686a537d301ad04005cfeed67000` had
120 consistent rows in the register, 12 expected defective examples and
one passing sample. Its earlier validation used schema checks and simulated
tool responses. Running the unmodified self-test in each Docker image exposed
two distinct failures.

| Compiler | Expected result | Observed result |
|---|---|---|
| 1.26.12 | Explicit version rejection | Self-test exited 1 at the hardcoded 1.27.5 gate |
| 1.27.5 | Clean sample then 12 rejections | Revive failed to initialize the defer rule. Linter exit 7, self-test exit 1 |

The string argument `loop` had to be nested inside a list for the pinned
Revive implementation. A schema match did not establish that the analyzer
could initialize. The old run printed zero issues alongside the setup
failure. A finding count is meaningful only with the correct exit code.

## Conclusions

The original kit could not establish its own enforcement claims. The
revised control suite separates expected findings from incomplete execution
and uses real compilers for both supported language versions.

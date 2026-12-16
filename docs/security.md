<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Security objectives and experiment notes

**B14–B16 · 16 December 2026 · Linux amd64**

A caller can own an order and still lack permission to change its owner.
A release statement can carry a valid signature and still describe the wrong
builder. These two decisions need independent expectations. The service
must know what each caller can do. A release verifier needs an approved
build process and a trusted source of keys.

## Choose the assessment scope

Use every profile that applies to the product. For example, a public
project distributing a web service uses all three profiles below in
addition to the baseline.

| Profile | Pinned reference | Population |
|---|---|---|
| `service` | [OWASP ASVS 5.0.0](https://asvs.owasp.org/) | 70 L1 requirements and 183 additional L2 requirements |
| `open-source` | [OpenSSF OSPS Baseline 2026.08.28](https://baseline.openssf.org/versions/2026-08-28) | All 24 L1 controls |
| `distribution` | [SLSA 1.2 Build L2](https://slsa.dev/spec/v1.2/build-requirements) | Three producer rows, three platform rows and the shared security requirement |

The register in `standard/controls.json` includes 284 review entries.
For each it identifies an owner role, evidence class, suggested evidence,
a rationale and any supporting GDCS directives. A `supports` link identifies
a contribution to the objective. It leaves every external decision open.
Eleven previously external-only ASVS entries now identify conditional Go
support. SEC-13 governs quarantine and publication of untrusted files.
SEC-14 concerns providers and consent stores. SYS-06 covers the Go browser
bridge, while NET-09 applies to media processing. Review external JavaScript,
deployed scanners, actual provider flows, credential custody and negotiated
media settings separately. A consumer of someone else's service must still
assign evidence to the responsible operator. DEP-10 covers private services
and MEM-02, MEM-03, MEM-07 and applicable MEM-12 strengthen lifetime review.
A link alone changes no external verdict.

The ASVS identifiers follow OWASP's versioned convention. The input was
the English CSV from the [5.0.0 release](https://github.com/OWASP/ASVS/releases/tag/v5.0.0_release).
The register records its SHA-256. Select rows with `L` equal to 1 or 2,
strip the leading V from `req_id` and prepend `v5.0.0-`. The OSPS identifiers
follow the Level 1 index. SLSA identifiers beginning with
`SLSA-1.2-BUILD-` are local labels for the sections linked by the
`anchor` field. The shared security row covers the operational safeguards
that apply across levels. Use the cited specifications for detailed criteria
and exceptions. The register contains GDCS review guidance.

Each edition's identifier and level set is pinned in `tools/security.py`.
The fingerprint is SHA-256 over sorted UTF-8 lines of `id=level`, joined
with LF and no trailing LF. Review edition changes, added or retired IDs,
levels, links and evidence needs together before updating a fingerprint.
These fingerprints guard against omissions and accidental substitutions.
They do not validate the interpretation of a control.

Risk tags refer to the [OWASP Top 10 for 2025](https://top10.owasp.org/2025/)
and [API Security Top 10 for 2023](https://api-security.owasp.org/editions/2023/en/0x11-t10/).
They help reviewers find related failure modes. They add no assessment rows.

| Decision | Register entry | Relevant GDCS guidance | Additional evidence |
|---|---|---|---|
| Can a writer update the owner field? | `v5.0.0-8.2.3` · API3:2023 | SEC-09 | Field matrix, denied write and persisted record |
| Can another tenant see this record? | `v5.0.0-8.4.1` · API1:2023 | SEC-01, SEC-09 | Query filters, cache keys and tenant tests |
| Can a short query trigger excessive work? | `v5.0.0-4.3.1` · API4:2023 | NET-08 | Query budgets, measurements and overload recovery |
| Can contributor code inherit publishing rights? | `OSPS-BR-01.03` · A03:2025 | DEP-07 | Runner permissions, secret grants and event review |
| Which system produced a signed statement? | `SLSA-1.2-BUILD-AUTHENTICITY` · A08:2025 | DEP-09 | Trust configuration, signer evidence and platform assessment |

## Record gaps separately

Generate a blank assessment from the repository root with Python 3.

```sh
python3 tools/security.py --profile service --profile open-source \
  --profile distribution > security-gaps.json
```

All 284 entries start as `missing`. For an assessment, supply
`--evidence decisions.json` with an object keyed by control ID. The same
object can populate the optional `controls` field of a GDCS evidence
packet. The integrated runner writes a separate `security-gaps.json`.
A synthetic example follows.

```json
{
  "v5.0.0-8.4.1": {
    "status": "partial",
    "evidence": "review/tenant-orders-17",
    "rationale": "The handler rejects another tenant. Cache isolation still needs review."
  }
}
```

Keep evidence references free of secrets. The reporter checks the shape of
each record and treats the reference as text. Reviewers must inspect the
evidence itself, its currency and the justification for each decision.
An unknown ID, a duplicate JSON key, an out-of-scope decision or a blank
justification invalidates the input. An `inapplicable` decision also needs
evidence and rationale. A missing entry stays visible.

The report uses `findings` if any decision is `failed`. Otherwise it uses
`incomplete` for any missing or partial decision, for an empty assessment,
or when an entire selected framework lacks a verified entry. A `reported`
report means every entry has a reported decision of `verified` or
`inapplicable` and each selected framework has at least one verification.
The standalone command returns zero on a successful report and two for
invalid input. Read the report status to enforce a separate adoption gate.
The external status has no effect on GDCS conformity. Neither the mapping
nor these experiments certify compliance with a third-party standard.

## Hypotheses and method

1. **B14 · Prevention.** A one-field order handler should reject ambiguous,
   over-budget and out-of-policy requests before they change state. A valid
   request at the byte limit should still succeed after each rejection.
   Two simultaneous submissions should commit once.
2. **B15 · Access.** Tenant, owner, role and credential validity must each
   constrain access. A reader should see only the approved projection.
   Denied writes should preserve the complete prior record.
3. **B16 · Integrity.** A trusted signature and a matching artifact and
   process should be necessary for acceptance. A valid signature on an
   unexpected statement should fail.

The fixture uses Go's standard library, an in-memory order, a simulated
trusted session store, a logical clock and HTTP request recorders. Each
negative service case checks the response, cache policy, event and
unchanged record. The concurrency case runs two goroutines and accepts
either completion order. The release fixture signs a small synthetic
binding with an ephemeral Ed25519 key. It checks the public key, expected
fields and a SHA-256 digest of supplied bytes. It never loads a real
signing key.

Five Python tests check profile selection, identifier sets, directive
references, risk tags, decision aggregation and rejection of malformed
records. These tests also verify that an empty evidence packet grants no
control credit. They run before the Go tests.

## Reproduction

Run from the source checkout. Build each reference image, then execute the
battery with the network disabled, a read-only source mount and four
processors. The image supplies the Go 1.26.12 formatter for the fixture's
Go 1.26.0 module on both compilers.

```sh
set -eu
for v in 1.26.12 1.27.5
do
  docker build --platform linux/amd64 --build-arg "GO_VERSION=$v" -t "gdcs:$v" .
  docker run --rm --network none --cap-drop ALL --security-opt no-new-privileges \
    --cpus 4 --memory 5g --pids-limit 1024 -e GOMAXPROCS=4 \
    -v "$PWD:/src:ro" --tmpfs /src/.references:ro,noexec,nosuid,nodev \
    "gdcs:$v" python3 tests/security/run.py
done
```

The runner checks formatting and invokes `go test -json -race -count=1 .`
in `tests/security/testdata`. It rejects skips, test failures and missing
case counts. A single run per compiler produced the records in
`evidence/security/1.26.12.json` and `evidence/security/1.27.5.json`.
They identify individual passing cases, the compiler and the digests of
the mapping, tests and reporter.

## Observations and limits

| Compiler | Register tests | B14 | B15 | B16 | Race reports |
|---|---|---|---|---|---|
| Go 1.26.12 | 5/5 | 9/9 | 17/17 | 10/10 | 0 |
| Go 1.27.5 | 5/5 | 9/9 | 17/17 | 10/10 | 0 |

Both compilers accepted 32 bytes and rejected 33 for the same small order
with different trailing whitespace. Duplicate keys, malformed input,
unexpected media, invalid quantities and policy unavailability produced
the expected failures. Concurrent requests yielded one success and one
conflict. This supports bounded decoding and atomic transition checks
under NET-08 and SEC-10. Real limits must reflect expansion, fan-out,
latency and available memory.

Fourteen paired read and write denials covered seven principal changes.
Three additional cases exercised reader permissions, a forbidden field and
a different object. The reader received only the public quantity.
This supports explicit field and object decisions under SEC-09. The
fixture cannot assess real identity providers, revocation propagation,
database isolation, intermediaries or log delivery.

The release check accepted one expected statement and rejected nine
alternatives. Five cases each changed one expected attribute and signed
the new statement with the trusted key. Another kept the original valid
signature and changed only the artifact bytes. DEP-09
therefore calls for independently established expectations. A real
deployment still needs provenance format validation, platform-generated
evidence, trust management, hosted build records and consumer retrieval
tests. The local model establishes none of these properties for a release.

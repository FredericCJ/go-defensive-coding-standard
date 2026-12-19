<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Mutants and fuzzing

**GDCS 5.0.0-rc.4 · 19 December 2026 · Linux amd64**

A retry after a lost receipt should return the original reservation.
Reusing the same key with a different quantity should fail. A test
that only books once cannot tell these two cases apart. The
[practice guide](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/mistakes/)
uses mistakes like this to ask what a test, tool or reviewer can observe.

## Hypotheses and decision rules

1. A single plausible mistake can change an observable outcome even
   when the program compiles. A test must distinguish the mistake from
   its nearest correction for the intended reason.
2. The same checks should hold on a second set of challenges and on both
   pinned compilers. A compiler error in a behavioral case, timeout,
   unrelated diagnostic or broken correction invalidates that comparison.
3. Generated inputs should preserve stated invariants at boundaries where
   ordinary examples give little information. A failing property needs a
   reproducible input and a disposition. Any incomplete run must stay
   visible and cannot qualify as a completed campaign.

All examples are original synthetic exercises. No student or adopter
submissions were collected. The unit of analysis is a designed pair or a
single property run. Neither can measure how often people make a mistake.

## B34 · One decision at a time

For each directive we wrote a short mistake and a matched correction.
One decision may change several source lines. We assigned each pair to
the narrowest observation available. We isolated the 33 additional
challenges across all 21 chapters and froze the catalogue before the
formal comparison. During harness calibration H09 reached the intended
panic on a slice inside an interface key. The assertion omitted a colon
in the runtime message. We corrected that assertion before freezing.
The authors knew the examples. This is a second set of regression cases,
without a blind evaluation or independent scoring.

| Population | Behavior | Checker | Parser | Review | Total |
|---|---:|---:|---:|---:|---:|
| One per directive | 60 | 7 | 2 | 96 | 165 |
| Additional challenges | 13 | 3 | 0 | 17 | 33 |
| Combined | 73 | 10 | 2 | 113 | 198 |

The [catalogue](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.4/assets/mistakes.json)
contains both arms, reasons and executable recipes. Its SHA-256 is
`b442a1d645df303a767f0d0e53f77f564a97034e62ad51c3a4eb3caaef61e3b8`.
The challenge digest in the file covers the ordered challenge records.

- **Behavior.** In separate packages, run the same named test with race
  detection against both arms. Require a passing correction and exactly
  the expected contract witness from the mutant. A deliberately expected
  panic has to match the tested failure. A broken build is inconclusive.
- **Checker.** Use disposable modules and compare the intended diagnostic
  and exit status. Eight cases exercise layout or typed findings. Two
  exercise refusal of an unapproved pin or unsupported language version.
  A refusal cannot demonstrate detection of a source defect.
- **Parser.** Require the pinned formatter to reject the exact newline
  mistakes and accept the corrected forms. The same text can look
  reasonable to a reader unfamiliar with Go semicolon insertion.
- **Review.** Present the question, correction and reasoning. For example,
  H21 asks whether an approval still covers the current evidence.
  The recorder checks the disposition and rationale only. Nobody receives
  credit for a completed review from these records.

### Observations by kit

The RC1 baseline is the signed preview commit
`443f1c4435f62265253574fe306082a8a0f4f2a1`. We used the same RC4
measurement harness for both kits. Each run used a networkless Docker
container with four CPU equivalents. Executable outcomes below count
the two arms separately. A kill means the intended test distinguished
a mistake from its correction.

An initial local baseline container could not read the generated
catalogue under its unprivileged user. No comparisons completed there.
We repeated the comparison in an isolated checkout with readable
public inputs. Only verified complete runs contribute to the table.

| Kit | Go | Killed | Corrections passed | Survived | Inconclusive |
|---|---|---:|---:|---:|---:|
| RC1 | 1.26.12 | 85 | 85 | 0 | 0 |
| RC1 | 1.27.5 | 85 | 85 | 0 | 0 |
| RC4 | 1.26.12 | 85 | 85 | 0 | 0 |
| RC4 | 1.27.5 | 85 | 85 | 0 | 0 |

In each row 69 primary cases and 16 challenges contributed. The two kits
had identical checker executables. Only the checker probes can compare
those tools. We found no improvement in detection to report. The new
value is the test corpus and the explicit boundary between automation
and judgment. A bespoke assertion for a specific contract cannot predict
whether an unrelated program would detect the same mistake.

### Five small projects

The [classroom projects](https://github.com/FredericCJ/go-defensive-coding-standard/tree/v5.0.0-rc.4/classroom)
combine mistakes that interact. Each starter compiles. We copied each
project to a temporary directory and ran matching tests against the
starter and solution. Each starter failure had to match its test name
and message. We rejected a skipped test, race or unexpected panic.

| Project | Failure to explain | Failed | Passed | Solution passes |
|---|---|---:|---:|---:|
| Grade importer | A bad final row changes earlier grades | 5 | 1 | 6 |
| Marking assignments | A worker gets the wrong job or ignores cancellation | 3 | 2 | 5 |
| Equipment desk | A lost reply leads to a second reservation | 3 | 2 | 5 |
| Print order | A final fragment or extra record escapes validation | 7 | 2 | 9 |
| Sensor collector | Reused storage changes another tenant's data | 5 | 1 | 6 |

Both compilers returned the same 23 expected failures and eight passing
starter controls. All 31 solution tests passed under race detection on
each compiler. These are test counts. One repair can affect several tests.

## B35 · Fuzzing contracts

We used the Go fuzz engine with two workers per target. Replay the seed
corpus, build the instrumented packages serially, then give each of 12
targets five minutes per compiler. A fresh container has no network.
It receives only the selected files, driver and vendored dependencies.
The final runs used CPU sets 0–7 and 16–23 respectively on the same
machine. Timing includes startup and shutdown. The last Go progress
counter gives executions, including repeated values and inputs rejected
by bounds. The count cannot establish a number of distinct paths.

The first eight targets exercise small reference implementations. The
last four drive GDCS parsing or decision code. The review model starts
after authentication. The release model reduces the register to two
duties. Separate signed matrix tests cover the signature checks.

| Target | Invariant | Go 1.26.12 | Go 1.27.5 |
|---|---|---:|---:|
| Arithmetic | Checked size against an arbitrary-precision result | 8,019,123 | 4,640,208 |
| Equality | Runtime comparability of a dynamic value | 7,074,408 | 4,390,216 |
| Framing | Exactly one bounded unsigned JSON integer | 8,440,060 | 5,467,168 |
| Decoding | Commit the grade only after full validation | 5,919,381 | 3,605,582 |
| ShortIO | Preserve the fragment accompanying the last error | 5,664,554 | 4,725,446 |
| Ownership | Independent views and clearing of spare capacity | 8,365,655 | 4,662,352 |
| Cancellation | Stop admission at the controlled handoff | 5,586,301 | 3,766,396 |
| Replay | Tenant stock agrees with a receipt journal | 8,261,659 | 5,485,121 |
| Evidence | Reject decoded duplicate names, preserve integers | 3,077,498 | 2,074,245 |
| Review | Scope, validity, separation and attachment identity | 719,362 | 609,009 |
| Workload | Schedule bounds and nearest-rank quantiles | 132,957 | 68,736 |
| Release | Admit only permitted variant and claim combinations | 441,948 | 324,399 |
| **Total** | **12 targets** | **61,702,906** | **39,818,878** |

The final campaigns completed 101,521,784 executions across 24 target runs.
No invariant failed in these runs. This total excludes the separate
B04–B11 parser measurements, earlier attempts and CI smoke runs.

### RC2 interrupted attempts and replay

The previous [RC2 study](https://fredericcj.github.io/go-defensive-coding-standard/v5.0.0-rc.2/mutation-study/)
records the following calibration history. RC3 retained the regression
seed. Both campaigns on the initial RC3 draft completed 101,567,149
executions in total. Clarifying ERR-03 changed the catalogue digest.
RC3 repeated both full campaigns for the revised text. The table above
reports the fresh RC4 runs. The earlier draft records remain in signed
commit `bd069689082091896d85366ee127d4f33bf25507`.

- During development the release target was absent in one smoke run
  per compiler. Go exited successfully without fuzzing it. The counter
  check rejected both runs. With the new tests overlaid on RC1, a
  1,000-execution smoke budget per target completed on both pins.
- In the first timed comparison the Go 1.27.5 compiler stopped with
  SIGSEGV while building `go/parser` for Replay. That worker never
  processed an input. We moved the instrumented builds before the
  timed phase. A separate local Go 1.26.12 vet compilation also faulted.
- In the next comparison the 1.27.5 Evidence worker stopped after
  about 50 seconds. Go reported an unexpected termination and saved
  `8e61febec46244bb`. The input combines four invalid UTF-8 bytes with
  depth 111 and mode 144. We replayed the exact saved case 1,000 times
  per compiler. None reproduced the failure. We retained the input as
  a permanent seed and reran both complete campaigns on disjoint CPU sets.

The cause of the interruptions remains unknown. The records in
`evidence/fuzz-attempts.json` contain the superseded runs, diagnostic
extracts, log digests and the saved input. None contributes to the
table. A passing repeat cannot rule out an intermittent fault.

## Reproduction

Use a trusted, full checkout and the maintenance tools in the README.
Run in a disposable copy. The release options replace measured evidence.
The CPU sets below require 24 logical CPUs. Adjust placement to the
runner and record the difference. Build the RC1 kit in its own checkout
using the signed revision above, then copy that kit to `build/rc1-kit`
in the RC4 checkout. The baseline command checks its three pinned digests.

```sh
gdcsdev kit
gdcsdev catalogue --check
go test -race -count=1 ./classroom
for v in 1.26.12 1.27.5
do
  gdcsdev mistakes "$v" --baseline
  gdcsdev mistakes "$v" --release
done
GDCS_CPUSET=0-7 gdcsdev fuzz 1.26.12 --release
GDCS_CPUSET=16-23 gdcsdev fuzz 1.27.5 --release
gdcsdev verify-mistakes
gdcsdev verify-fuzz
```

Omit the fuzz release option for the shorter CI budget. The four
`evidence/mistakes-*.json` records preserve the individual outcomes.
The two `evidence/fuzz-1.*.json` files bind each target, time interval,
progress line and count to the tested sources. Preserve any failing
scratch directory under `build/` before rerunning. Replay a saved input
against the corresponding revision before reducing it.

## Conclusions

The first two hypotheses held in the reviewed sample. The five labs
show why passing one ordinary example is weak evidence. The third
hypothesis is limited by finite budgets, bounded models and the two
unresolved interruptions. Keep these regression cases. Seek independent
examples and run the campaigns on other hardware before estimating
general effectiveness. RC3 strengthens 27 directives. The [additional
experiments](resilience-study.md) challenge these obligations independently.

# Go change review

Record the commit, reviewer, build tags, target, module list, tool versions and links to retained CI evidence. Mark each item pass, fail or inapplicable with a reason.

- [ ] SRC / FMT / IMP — Editor and formatter agree. Fixtures, generated files and module changes have the intended diff. No new code is hidden by tags, exclusions or ignored directories.
- [ ] NAM / DOC / API — The exported contract describes units, nil, ownership, concurrency, partial results and compatibility. Dependencies and state have owners.
- [ ] CTL / ERR — Unknown states, exceptional exits, wrapping and cleanup errors follow the design. Failure paths are covered.
- [ ] NUM / DAT — Bounds are checked before arithmetic and conversion. Aliasing, lifetimes, nil maps, encoding and target width are covered by tests.
- [ ] RES / CON / CTX — Acquisitions have a release path. Every goroutine has a stop path and an owner who observes completion. Locks, channel closing and cancellation have been reviewed.
- [ ] INP / SEC / NET — Documented trust boundaries, input limits, authorization, secret handling, TLS, redirects and timeouts have negative tests as applicable.
- [ ] SYS — Every low-level boundary has a named owner, layout and lifetime evidence, and target tests. No unreviewed unsafe imports or compiler directives.
- [ ] DEP / TST — Native checks, cross builds, actual target tests, race and fuzz evidence cover the delivery matrix. Vulnerability results have a timestamp and database provenance.
- [ ] GOV — Each exception matches the active scope and decision register. Approval, expiry, residual risk and alternative controls are current.

Record remaining findings and the release decision. Treat an unexecuted required check as incomplete.

## Change from the first proposal

The former group labels map to more specific clauses in revision 2.0. Update open deviations to the exact new ID. Previous approvals need review if the requirement changed.

| Previous | Current |
|---|---|
| F01 | SRC, FMT, IMP |
| S01–S03 | NAM, DOC, IMP, CTL |
| C01–C02 | CTL, DOC |
| E01–E02 | ERR |
| D01–D02 | NUM, DAT, ERR |
| L01–L02 | RES, CON, CTX |
| B01–B02 | SYS, SEC, INP, NET |
| W01 | GOV |

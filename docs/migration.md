<!-- SPDX-FileCopyrightText: 2026 FredericCJ -->
<!-- SPDX-License-Identifier: MPL-2.0 -->

# Migrating from GDCS 3 to GDCS 4

The change in major version is for the tool interface. Keep your directive
IDs, profiles, owner assignments and review history. The 165 obligations,
levels and applicability rules are unchanged. Revisit evidence tied to an
older checker, build context or source revision.

## Install in parallel

Use a disposable Linux amd64 runner with Docker. Keep your v3 installation
until the two jobs agree on a known good checkout and a deliberately faulty
fixture. The [comparison study](migration-study.md) describes how this
repository compared reports. The [self-assessment](self-assessment.md)
documents the boundaries of the project's own checks.

1. Start in the distribution directory. For a published release, verify the
   tag, GitHub release, each asset and its provenance against the expected
   repository and revision. For a review build, compare its manifest with a
   trusted independent build of the signed PR. A PR artifact has no release
   attestation.
2. On the runner, create an empty directory outside the project. The example
   uses a location under the current user's home and deliberately fails if
   it already exists. Verify the archives **before** extracting them.

```sh
set -eu
version=4.0.0-rc.1
sha256sum -c SHA256SUMS
export GDCS_HOME="$HOME/gdcs-$version"
mkdir -m 700 "$GDCS_HOME"
tar -C "$GDCS_HOME" -xzf "gdcs-$version-conformity.tar.gz"
tar -C "$GDCS_HOME" -xzf "gdcs-$version-config.tar.gz"
tar -C "$GDCS_HOME" -xzf "gdcs-$version-ci.tar.gz"
"$GDCS_HOME/bin/gdcs" version
```

3. Install the kit read-only for project jobs. Apply the reviewed lint
   configuration and reconcile Git attributes and EditorConfig with local
   policy. Keep the Dockerfile, executables and GDCS sources outside the
   assessed tree. Bundling an extra module changes the scope of assessment.
4. Keep `.gdcs.json` in the project. Use schema version 4 for a full
   assessment. Run the two checks below from a complete project checkout.
   A module targeting Go 1.27 needs only the second job.

```sh
GO_VERSION=1.26.12 "$GDCS_HOME/bin/gdcs" adopt
GO_VERSION=1.27.5 "$GDCS_HOME/bin/gdcs" adopt
```

Use a one-use GitHub runner in the `gdcs` group or an isolated GitLab shell
runner. Set `GDCS_HOME` in the protected runner environment. The templates
run the same command with an explicit version. Restrict access to the runner
pool, discard each VM after use, supply no secrets and treat project tests
as untrusted. Jobs that download modules or vulnerability data need approved
services. Supply `GDCS_DB` as an absolute extracted database path for a
network-disabled project check with locally available dependencies.

## Replace the entry points

The commands inside the image resolve the bundled policy through `GDCS_HOME`.
For custom invocations use the Dockerfile in the kit. Keep the project
mounted read-only at `/src`, the tools on `PATH` and the outputs on their own
writable mount. See the [assessment procedure](conformity.md).

| Previous entry point | Replacement | Run where |
|---|---|---|
| `sh ci/adopt.sh` | `"$GDCS_HOME/bin/gdcs" adopt` | Runner host |
| `tools/check-go.py` | `gdcs check` with the existing check flags | Reference image |
| `tools/test-profile.py` | `gdcs test-profile` | Reference image |
| `tools/security.py` | `gdcs security` with matching profiles | Reference image |
| Analyzer template | `gdcscheck` | Installed automatically in the image |
| `tools/generate.py` and `tools/lineage.py` | `gdcsdev generate` and `gdcsdev lineage` | Standard maintainers |
| `ci/record.py` | `gdcsdev battery VERSION --release` with `GDCS_DB_ZIP` | Standard maintainers |
| Memory and service drivers | `gdcsdev memory VERSION` and `gdcsdev continuous VERSION` | Standard maintainers |
| Publishing and review scripts | `gdcsdev setup --review`, `site`, `pdf`, `kit`, `bundle` and `proof` | Standard maintainers |

## Reconcile the result

- Preserve exits 0 for the requested successful checks, 1 for findings and
  2 for incomplete validation or invalid inputs. Treat any nonzero exit as
  blocking. Preserve the original reports before the next run replaces
  `gdcs-reports/VERSION/`.
- Compare modules, targets, rule IDs, paths and statuses in the summary,
  JSON and SARIF. Account for temporary prefixes and new tool digests.
  Keep the separate security gap report. Its presence proves neither
  success nor reviewer approval.
- Full assessment requires a complete Git index. Remove sparse checkout,
  skip-worktree and assume-unchanged flags. Use separate read-only subject,
  evidence and trust inputs. Generate fresh context, collect new signatures
  and use a fresh, distinct report directory.
- Historical evidence stays with the signed v3.1.0 edition. The v4 experiment
  files use structured group records and separate memory runs. These
  research files are distinct from adopter report and evidence contracts.

## Roll back safely

Keep the previous verified kit, original pipeline configuration and
reports together. To investigate a disagreement, run the previous job
on a fresh copy of the same commit using its own tool inventory. Record
both outcomes and block promotion until the difference is explained.
Never apply a v3 approval to a v4 context.

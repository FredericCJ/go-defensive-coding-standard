# Go defensive coding standard · 2.0

This kit contains a project standard, a register of checks, configuration and CI tools. Keep the original in version control. The release date is 16 December 2026.

## Adopt the profile

1. Read the standard and review the exceptions and scope before enforcing it. The Markdown source and PDF are in `docs/`. The register is `docs/rules.csv`.
2. In a clean branch merge `.editorconfig`, `.gitattributes` and `.golangci.yml` into the Git root. Preserve unrelated rules. In EditorConfig place narrower matches after broad ones and keep a single `root` declaration. Merge the linter sections explicitly. The scripts expect the exact root name `.golangci.yml`.
3. Copy the two scripts under `tools/`. Review changes to line endings before committing. Set an 80-column ruler and turn off automatic reflow, generic trailing-space cleanup and editor guesses about indentation for Go. The profile requires no automatic format-on-save action.
4. Provision the pinned tools below in a controlled build image. Run the sample checks and then the full native check from the Git root. Both must succeed before enabling a required job. Run the tools on trusted source or in an isolated, unprivileged runner. Go tests, compilers and native builds can execute project-controlled code.
5. For GitLab, include `ci/gitlab-go.yml` in your CI definition after adapting the runner, stages and project-specific targets. Make successful jobs mandatory in branch protection. The example expects a pre-provisioned Linux runner. It deploys nothing.

## Reference tools

| Tool | Selection | How to obtain it |
|---|---|---|
| Go and gofmt | 1.27.5 | [Official binary archives and checksums](https://go.dev/dl/) |
| golangci-lint | v2.16.0 | [Release archive and checksums](https://github.com/golangci/golangci-lint/releases/tag/v2.16.0) for your platform |
| govulncheck | v1.11.0 | Build the pinned module using the command below. The runner inspects Go build metadata. |
| Python | 3.10 or newer | Standard library only. No pip dependencies. |
| Git | A maintained Git release | Used for the repository inventory, including non-ignored new files. |
| C compiler | Required for the Linux race job | Use a supported native target with cgo available. |
| Editor | Any EditorConfig-compatible editor | Optional gopls for editor feedback. CI is authoritative. |

Use a trusted Go distribution with a verified checksum. Set the build image PATH to put the approved tools first. For a Unix shell after installing Go and golangci-lint, the following installs just the scanner in your user tool directory.

```sh
export GOTOOLCHAIN=local
export GOBIN="$HOME/.local/bin"
export PATH="$GOBIN:$PATH"
go install golang.org/x/vuln/cmd/govulncheck@v1.11.0
go version
golangci-lint version
go version -m "$(command -v govulncheck)"
```

The module's `go` directive defines its own language version. Do not raise that directive solely to install this profile. Review toolchain updates promptly, especially security patches. Update the pins in both Python files, the build image and the documented baseline together, then run the fixture and project checks.

## Commands

```sh
# Tool self-test using temporary files and no third-party Go modules.
python3 tools/test-profile.py

# File inventory, source bytes, gofmt, go.mod and go.work checks.
python3 tools/check-go.py --layout

# Full check for every discovered module on the native target.
python3 tools/check-go.py

# Examples for a repository with separate modules.
python3 tools/check-go.py --module processor --tags integration
GOOS=js GOARCH=wasm CGO_ENABLED=0 \
  python3 tools/check-go.py --module viewer --cross
```

The module arguments name directories containing go.mod. Use repeated `--module` options to select a subset. Without them all discovered module roots are checked. The layout pass always covers the full repository. Run from a complete checkout. The runner reads Git-tracked and non-ignored untracked files on disk. It skips missing files, `vendor` and `testdata` directories. It rejects symlinked source files. Check submodules independently. Review ignored generated outputs separately. Do not ship production code through excluded directories.

Each module runs in isolation with `GOWORK=off`, `GOTOOLCHAIN=local` and an empty process `GOFLAGS`. The runner uses the selected target environment and passes requested tags to lint, build, test and vulnerability analysis. The native path requires the race detector. The cross path omits execution of tests, so supply a separate test job on the target or its supported host. Use an additional integrated job for workspaces. The example assumes ordinary module resolution. Vendored or workspace-only builds need a reviewed adaptation, including a vendor reproduction check where applicable.

For local correction, review the exact set of changes. The following commands write files. Run the first two from a module with the profile at its root, and the third only from a workspace root. When the config is higher up, adjust `-c` accordingly.

```sh
golangci-lint fmt -c .golangci.yml
go mod edit -fmt
go work edit -fmt
```

Use `gofmt -w path/to/file.go` for an individual file. Regenerate machine-written outputs instead of patching them manually. Review `go mod tidy -diff` before deciding to run `go mod tidy`. The checker never applies formatting fixes. Commands may populate caches and access dependency and vulnerability services. Run in a disposable checkout, with approved private-module and database settings. The checker fails on module metadata drift detected at the end of a successful run.

## What is enforced

The profile enumerates 27 linters, including 19 selected Revive rules and ten Go Critic checks. The Staticcheck selection is its SA family. The separate unused analyzer handles dead definitions. Govet includes its release defaults plus four passes. Goimports manages imports. The installed Go toolchain supplies canonical gofmt for all inventoried files, including generated Go. The linter excludes files marked as generated according to the strict convention. Go's own test command can also run selected vet checks.

Every enabled diagnostic is blocking. There is no threshold by issue count. Review false positives narrowly. The shadow pass, G115, context propagation and strict errcheck are likely to need calibration on existing code. Do not equate a zero count with coverage of review rules. Use `docs/review.md` and `docs/deviations.csv` for the remaining evidence. The standard assigns no line-length failure, arbitrary complexity quota or coverage percentage.

For an existing codebase, inventory all findings, prioritize actual defects and track any temporary baseline in a dated migration plan. Require a clean profile run before claiming full adoption. Do not configure permanent repository-wide skips for old code.

## Verification boundary

The supplied YAML was checked against the official v2.16.0 JSON schema and rule catalogue. EditorConfig patterns were tested with EditorConfig Core Python 0.17.1 and Git attributes with git check-attr. The Python helpers were checked for syntax, file checks and orchestration using simulated tool responses. This build environment had no usable Go toolchain. The native analyzer and compiled fixture results remain to be confirmed by the packaged self-test on a provisioned runner.

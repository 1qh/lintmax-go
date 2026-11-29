# lintmax-go

Maximum-strictness Go quality gate in one command. Zero per-project config. Designed for coding agents, not humans.

## The lintmax family

| Variant | Language | Command |
| --- | --- | --- |
| [lintmax](https://github.com/1qh/lintmax) | TypeScript and JavaScript | `lintmax` |
| [**lintmax-go**](https://github.com/1qh/lintmax-go) | Go | `lintmax-go` |
| [lintmax-py](https://github.com/1qh/lintmax-py) | Python | `lintmax-py` |
| [lintmax-rs](https://github.com/1qh/lintmax-rs) | Rust | `cargo lintmax` |
| [lintmax-cs](https://github.com/1qh/lintmax-cs) | C# and XAML | `lintmax-cs` |

Every variant is built to 1 contract: the same 4 commands, `ok` on success and detail only on failure, every rule at error or off, tools always at their latest release, and no per-project rule configuration. A variant that departs from it names the departure under Strictness policy.

## Why

Build and vet verification alone leaves nil safety, whole-program unreachable functions, dependency vulnerabilities, and capability changes to additional analyzers.
`lintmax-go` combines those analyses with `golangci-lint`, source compaction, shuffled race tests, and dependency staleness checks.
Optional shell and repository checks extend coverage beyond Go sources.

## Install

```sh
go install github.com/1qh/lintmax-go@latest # Go module
go install . # Source checkout
brew tap 1qh/tap # Homebrew tap on macOS
brew install --cask lintmax-go # Homebrew cask on macOS
curl -fsSL https://raw.githubusercontent.com/1qh/lintmax-go/main/install.sh | sh # Release binary installer
```

Gate commands require Go to install child tools and run Go checks; the shell installer defaults to `/usr/local/bin` and does not verify release checksums.

## Commands

| Command | Does |
| --- | --- |
| `lintmax-go fix` | Refresh tools, apply safe fixes, refresh the capability baseline, and gate without dependency vulnerability scans. |
| `lintmax-go check` | Refresh tools and verify without explicit transform/autofix writes; include vulnerability scans and capability comparison. Tool installation, cache writes, and module staleness checks can still write files. |
| `lintmax-go version` | Print the version. |
| `lintmax-go config` | Print raw embedded `golangci-lint` YAML before runtime scope and exclusions. |
| `lintmax-go rules` | Refresh tools and forward the installed linter listing under the runtime configuration. |

This variant implements 5 commands; there is no default: absent or unknown commands print usage, and arguments after the command are ignored.
A successful full gate prints `ok`, a cached success prints `ok (cached)`, and failures print grouped diagnostics and notes to stderr; success exits `0`, tool/gate errors exit `1`, and absent/unknown commands exit `2`, while notices, advisories, timing, and profile/cache errors can also appear on successful runs.

## Automatic, never a command

- Tool refresh: `fix`, `check`, and `rules` install 6 child tools concurrently with `go install` at `@latest`, subject to explicit pins. Local refresh skips for 24 hours only when all 6 binaries exist; installation failure aborts the command.
- Self-update: only `fix` in CI attempts `go install github.com/1qh/lintmax-go@latest`. Failure is ignored, and the running binary continues without restarting.
- Success cache: SHA-256 keys include the gate version and paths/content digests for `.go`, `.mod`, `.sum`, and `.lintmax-caps.json`, excluding `.git`, `vendor`, `node_modules`, and `dist`. Shell files, workflows, other repository files, environment switches, and child-tool versions are absent from the key. Only `fix` consumes it, with an existing baseline and successful capability refresh; hits skip later scans and tests. Both gate commands save successful keys, with no expiry.
- Staleness: uncached gates scan modules and version-tagged workflow actions unless skipped. Direct dependency updates and newer action majors outside the tolerance fail; all reported indirect updates are advisory. Action minor/patch updates and SHA/branch pins are outside the scan. Default tolerance is 0 days; release and module results cache for 24 hours, with module results keyed only by `go.sum`. Scan errors can silently skip checks. The gate does not upgrade workflow pins.
- CI: any nonempty `CI` or `GITHUB_ACTIONS` forces tool refresh while honoring pins, creates a temporary `GOLANGCI_LINT_CACHE`, and selects `--allow-parallel-runners`; local runs use `--allow-serial-runners`. A lock refusal without findings retries once after 30 seconds, then blocks.
- Optional repository formatting resolves each `dprint` plugin's latest release URL, falling back to seeded URLs on fetch failure.

## What runs

Refresh and cache handling precede these stages. Safe autofix and transform verification run first; the remaining stages launch concurrently in the listed order and then join.

| Stage | Tool | Covers | Enforces |
| --- | --- | --- | --- |
| Safe autofix, `fix` only | `go build`, `go vet`, native transform, `golangci-lint --fix`, `capslock` | Build/vet verification before and after fixes; concurrent capability scan | Broken fixes restore snapshots and undergo fixer attribution/retry; remaining failures block. Successful fixes write the baseline. |
| Transform verification | Native Go scanner/AST transform | Nondirective comment removal and blank compaction inside named functions; generated files skip, cgo-marker files retain comments, literals and embedded-field separators are protected | Pending changes block and request `fix`. |
| Lint and format | `golangci-lint` | `default: all`, tests included, readonly module downloads; `goimports`, `gofumpt`, `gci`, `golines`, width 123 | Error diagnostics block; embedded disables and scoped exclusions apply. |
| Dead code | `deadcode -test ./...` | Whole-program unreachable functions | Findings and scanner failures block. |
| Nil safety | `go vet -vettool=<nilaway> -json ./...` | Nil analysis; empty-output failure retries once | Findings and scanner failures block. |
| Staleness | Native module/action scans | Dependency updates and action major versions | Direct/action findings block; indirect findings are advisory. |
| Deep scans, `check` only | `govulncheck`, `osv-scanner`, `capslock` | Vulnerabilities and exact package/capability baseline comparison | Failures and capability gains/losses block; a `capslock` unexpected-expression panic skips its scan with a notice. |
| Shell, opt-in | `shfmt`, `shellcheck` | Carried `.sh` files excluding `.git`, `node_modules`, `vendor`, `testdata`; 2-space formatting and all style checks | Missing tools, output, or failure block; `fix` writes formatting. |
| Repository, opt-in | `dprint`, `typos` | JSON, Markdown, TOML, Dockerfile, YAML, CSS-family, markup, GraphQL, SQL; width 123, indent 2, LF; spelling | Missing tools/failures block; `fix` formats but does not apply spelling fixes. |
| Duplicate constants | Native package analysis | Same-type/value package strings of length at least 3 with at least 2 names sharing domain tokens | Findings block. |
| Dead constants | Native package analysis | Unread unexported package constants; test uses count; generated files, test declarations, locals, exported names, and `iota` groups excluded | Findings block. |
| Float division | Native Go AST/type scan | Converted name or `len(...)` float denominators without a matching operand comparison in the function | Findings are advisory; scanner errors block. |
| Identifier idiom | Native source scan | `k` plus 2–3 hexadecimal digits and an uppercase letter, or `ks` plus uppercase; names beginning `k8s` excluded | Findings/errors block, including matches in strings/comments. |
| Script executable mode | Git index scan | `.sh` entries | Mode must be `100755`; Git failure skips the check. |
| Tests | `go test -p=<n> -shuffle=on -vet=off [-race] ./...` | Shuffled tests with race detection enabled by default | Failure blocks with the last 20 output lines. |

## Project inputs

- The current directory selects the root; there is no path flag. `go.mod` supplies first-party `exhaustruct` scope without changing embedded rules; an unreadable/empty module path leaves configuration unscoped. Consumer `golangci-lint` files are not merged.
- `.lintmax-caps.json` supplies accepted package/capability pairs; `fix` writes the scanned set and `check` requires exact agreement. It cannot alter other stages. Minimal empty baseline shape:

  ```json
  []
  ```

- Root `typos.toml` replaces all generated spelling settings, including vocabulary and exclusions. It cannot change Go rules or `dprint` configuration; `dprint` receives an explicit generated configuration.
- Generated Go banners affect exclusions, with different recognition scopes for linting, transformation, and dead constants. Fixed paths and banners determine generated scope; there is no consumer generated-path manifest or allowed-character file.
- Source directives such as `//go:`, `//go:embed`, and `//nolint` survive comment stripping. Suppression behavior belongs to the external tool; there is no custom exceptions file.
- `.go`, `go.mod`, `go.sum`, `go.work`, `go.work.sum`, and embedded assets participate in safe-fix rollback/replay. Module graphs and `go.sum` feed staleness; workflow action pins feed action staleness; Git entries select shell files and executable modes. These inputs do not override Go lint rules.

| Variable | Effect |
| --- | --- |
| `LINTMAX_CPUPROFILE` | Nonempty creates/truncates the profile path even for usage, `version`, or `config`; errors print and continue. |
| `GOBIN` | Preferred child executable directory when nonempty. |
| `GOPATH` | Fallback child directory is the literal value joined with `bin`; otherwise the user home plus `go/bin`. |
| `LINTMAX_PIN_GOLANGCI_LINT`, `LINTMAX_PIN_NILAWAY`, `LINTMAX_PIN_DEADCODE`, `LINTMAX_PIN_GOVULNCHECK`, `LINTMAX_PIN_OSV_SCANNER`, `LINTMAX_PIN_CAPSLOCK` | Trimmed nonempty values override install versions and log exceptions; blank means latest. Pin changes do not bypass a fresh local refresh cache. |
| `CI`, `GITHUB_ACTIONS` | Any nonempty value selects CI behavior, including `0` or `false`; self-update remains `fix` only. |
| `LINTMAX_TIMING` | Exactly `1` prints named phase durations rounded to milliseconds. |
| `LINTMAX_NO_CACHE` | Exactly `1` disables success-cache lookup/persistence; tool-refresh and staleness caches remain active. |
| `LINTMAX_NO_RACE` | Exactly `1` omits test race detection and uses all CPUs for package concurrency; otherwise half the CPUs, minimum 2. |
| `LINTMAX_SKIP_TEST` | Exactly `1` skips tests and gives linting all CPUs; otherwise linting uses half, minimum 2. |
| `LINTMAX_SKIP_STALENESS` | Exactly `1` skips module and action staleness. |
| `LINTMAX_STALENESS_TOLERANCE_DAYS` | Nonnegative integer days; invalid/negative values mean 0. Absent from the module cache key. |
| `GITHUB_TOKEN` | Nonempty authenticates action release API requests; repository releases also supply it to GoReleaser. |
| `LINTMAX_ALL_FILES` | Any trimmed nonempty value, including `0`, enables shell and repository stages. |
| `BINDIR` | Installer destination; default `/usr/local/bin`. |
| `GOLANGCI_LINT_CACHE` | Set to a temporary directory by the gate in CI; inherited by child processes. |
| `PATH` | Resolves `go`, `git`, `shfmt`, `shellcheck`, `dprint`, `typos`, and the bare `golangci-lint` help probe. |
| `HOME` | Home/cache/temp environment affects standard-library directory resolution indirectly. |
| `GITHUB_WORKSPACE` | Repository automation only: selects the workspace for wiping. |
| `RUNNER_LABEL` | Repository Actions variable selecting runners. |
| `GH_TOKEN` | Repository automation only: authenticates `gh`. |
| `REPO`, `KEEP_RUN_ID` | Repository automation only: select CI history retention. |
| `GITHUB_REF_NAME`, `GITHUB_REPOSITORY` | Repository automation only: select release/tag pruning. |
| `HOMEBREW_TAP_GITHUB_TOKEN` | Repository release automation only: publishes the cask. |

## Strictness policy

- Embedded lint severity is error or off; diagnostic/note findings block. Indirect dependency and float-division findings are separate advisories.
- `default: all` inherits new bundled linters. `govet`, `staticcheck`, `gocritic`, and `revive` enable all with documented exceptions.
- Disables have concrete reasons in `internal/config/golangci.yml`: style conflicts, crashes, deprecation, or parity decisions. The shipped list is nonempty; generated paths, `cli/` and `cmd/` bans, and fuzz test packaging have scoped exceptions.
- `exhaustruct` remains enabled with module-derived first-party scope; `context.Background` is banned beyond tests, subject to the `cli/` and `cmd/` exemption. Exact installed linter counts and suppression-syntax guarantees are not established by the embedded configuration.

## Earned disables

| Rule | Reason |
| --- | --- |
| `wsl`, `wsl_v5` | Block whitespace conflicts with compact style. |
| `nlreturn` | A blank before return conflicts with compact style. |
| `gomodguard` | Deprecated in v2.12.0; active `gomodguard_v2` replaces it. |
| `exhaustruct_v5` | Bundled v5.0.3 panics and kills the metalinter; `exhaustruct` covers first-party structs. |
| `modernize/newexpr` | Go 1.27 rewrite crashes the `capslock` SSA builder. |
| `modernize/embedlit` | Promoted-field rewrite conflicts with `exhaustruct` missing-field enforcement. |
| `govet/fieldalignment` | Packing conflicts with readable JSON DTO order; no JavaScript equivalent. |
| `staticcheck/ST1000` | Package comments conflict with comment stripping. |
| `gocritic/unnamedResult` | Named multi-returns conflict with `nonamedreturns`. |
| `revive/exported`, `revive/package-comments` | Required documentation conflicts with comment stripping. |
| `revive/add-constant` | Flags 0/1; disabled for no-magic-numbers parity. |
| `revive/function-length` | Max-lines-per-function parity; cyclomatic checking remains. |
| `revive/cognitive-complexity` | No `lintmax`/ESLint equivalent. |
| `revive/flag-parameter` | No equivalent; boolean mode parameters are idiomatic for CLI orchestration. |
| `revive/confusing-results` | Conflicts with `nonamedreturns`. |
| `revive/max-public-structs` | Default cap of 5 is unsuitable for types/wire files; no `lintmax` equivalent. |
| `errcheck`, `revive/unhandled-error` writer exceptions | Listed `fmt` and `strings.Builder` writers are documented as never failing. |
| `forbidigo` under `cli/` and `cmd/` | Bootstrap stdout/environment use. |
| `testpackage` for `_fuzz_test.go` | Same-package fuzz convention. |
| Autofix only: `dupword`, `fatcontext`, `gocritic`, `noinlineerr`, `testifylint` | Declared unsafe for autofix without individual reasons; full non-fixing collection still runs them. Rollback attribution can exclude additional offending fixers during retry. |

## License

MIT

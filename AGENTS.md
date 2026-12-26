# AGENTS.md

<!-- cspell:words coderabbit -->

This file provides guidance to AI agents when working with code in this
repository. For developers and general project information, please refer to
[README.md](README.md) first.

## Repository Overview

`darvaza.org/x` is a Go mono-repo hosting mid-complexity packages with
minimal dependencies. Each package is a separate Go module providing
utility libraries that extend Go's standard library capabilities.

## Prerequisites

Before starting development, ensure you have:

- Go 1.25 or later installed (check with `go version`).
- `make` command available (usually pre-installed on Unix systems).
- `$GOPATH` configured correctly (typically `~/go`).
- Git configured for proper line endings.

## Packages

Each package has its own AGENTS.md file with detailed documentation:

- **cmp**: See [cmp/AGENTS.md](cmp/AGENTS.md).
- **config**: See [config/AGENTS.md](config/AGENTS.md).
- **container**: See [container/AGENTS.md](container/AGENTS.md).
- **fs**: See [fs/AGENTS.md](fs/AGENTS.md).
- **net**: See [net/AGENTS.md](net/AGENTS.md).
- **sync**: See [sync/AGENTS.md](sync/AGENTS.md).
- **text**: See [text/AGENTS.md](text/AGENTS.md).
- **time**: See [time/AGENTS.md](time/AGENTS.md).
- **tls**: See [tls/AGENTS.md](tls/AGENTS.md).
- **web**: See [web/AGENTS.md](web/AGENTS.md).

## Common Development Commands

```bash
# Full build cycle (get deps, generate, tidy, build)
make all

# Run tests for all packages
make test

# Format code and tidy dependencies (run before committing)
make tidy

# Clean build artifacts
make clean

# Update dependencies
make up

# Run go:generate directives for all packages
make generate
```

## Working with Individual Packages

Each package has its own directory and can be worked on independently,
from the repository root:

```bash
# Per-module make targets (build, test, tidy, race, coverage, vet, ...)
make build-cmp
make test-cmp
make tidy-cmp

# Run a go command against one module
go -C cmp test ./...
```

## Architecture Principles

### Key Design Principles

- **Minimal dependencies**: Primarily the Go standard library and minimal
  golang.org/x packages.
- **Generic programming**: Extensive use of generics for
  type-safe utilities.
- **Interface-driven design**: For extensibility and testability.
- **Common foundation**: Each package depends on `darvaza.org/core` for
  basic utilities.

### Module Structure

- Each package is a separate Go module with its own `go.mod`.
- No circular dependencies between modules.
- Clear separation of concerns between packages.

### Code Quality Standards

The project enforces strict linting rules via revive (configuration in
`internal/build/revive.toml`, shared by every module):

- Max function length: 40 lines.
- Max function results: 3.
- Max arguments: 5.
- Cognitive complexity: 7.
- Cyclomatic complexity: 10.

Always run `make tidy` before committing to ensure proper formatting.

### Testing Patterns

Tests follow the conventions in `darvaza.org/core`'s
[TESTING.md](https://github.com/darvaza-proxy/core/blob/main/TESTING.md):

- Tables of two or more rows use a named case type, a factory taking the
  fields in semantic order, a `var _ core.TestCase` assertion and
  `core.RunTestCases`.
- Assertions use `core.Assert*` rather than `t.Errorf`; `core.S[T]()`
  creates test slices.
- Test files use the external `_test` package unless unexported access is
  required; those that need it are named `*_internal_test.go`.
- Comprehensive coverage for generic functions is expected.

### Build System

- Dynamic Makefile generation via shell scripts.
- Automatic detection of sub-modules.
- Integrated linting with golangci-lint and revive.
- Version-aware tool selection based on Go version.

## Build System Features

### Whitespace and EOF Handling

The `internal/build/fix_whitespace.sh` script automatically:

- Removes trailing whitespace from all text files.
- Ensures files end with a newline.
- Excludes binary files and version control directories.
- Integrates with `make fmt` for non-Go files.
- Supports both directory scanning and explicit file arguments.

### Markdownlint Integration

The build system includes automatic Markdown linting:

- Detects markdownlint-cli2 via dlx.
- Configuration in `internal/build/markdownlint.json`.
- 80-character prose line limit (120 in code blocks), strict formatting rules.
- Selective HTML allowlist (comments, br, kbd, etc.).
- Runs automatically with `make fmt` when available.

### CSpell Integration

Spell checking for both Markdown and Go source files:

- Detects cspell via dlx.
- British English configuration in `internal/build/cspell.json`.
- `check-spelling` target, integrated into `make tidy`.
- Custom word list for project-specific terminology.
- Checks both documentation and code comments.

### LanguageTool Integration

Grammar and style checking for Markdown files:

- Detects LanguageTool via dlx.
- British English configuration in `internal/build/languagetool.cfg`.
- `check-grammar` target, run on demand rather than by `make tidy`.
- Checks for missing articles, punctuation, and proper hyphenation.

### ShellCheck Integration

Shell script analysis for all `.sh` files:

- Detects shellcheck via dlx.
- `check-shell` target, integrated into `make tidy`.
- Uses inline disable directives for SC1007 (empty assignments) and SC3043
  (`local` usage).
- Checks for common shell scripting issues and best practices.

### Test Coverage Collection

Automated dual coverage reporting across all modules, described in
`darvaza.org/core`'s [BUILDING.md][building-coverage]:

- The `coverage` target runs tests with coverage profiling.
- Uses `internal/build/make_coverage.sh` to orchestrate testing.
- Generates both self-coverage and integration coverage perspectives.
- Tests each module independently.
- The `merged-coverage` target merges the modules' profiles into
  repository-wide reports.
- Stores results in `.tmp/coverage/` directory.
- Displays dual coverage summary after test runs.
- Automatic HTML report generation in `.tmp/coverage/` directory.
- Creates module-specific coverage targets (`coverage-<module>`).

### CI/CD Workflows

GitHub Actions workflows:

- **Build workflow** (`.github/workflows/build.yml`): Compiles every
  module across Go 1.25, 1.26 and 1.27. Host (Linux) `go vet` runs here via
  `make`'s `tidy` step.
- **Platforms workflow** (`.github/workflows/platforms.yml`):
  Cross-platform test and race, with the macOS and Windows runners
  gated behind Linux jobs.
  - `vet` runs `make tidy` for the windows and darwin targets, in a job
    for each of Go 1.25, 1.26 and 1.27. Its `go vet` compiles every
    module's packages and tests for the target without running them, and
    golangci-lint and revive check the files build constraints exclude on
    Linux. The second target runs even when the first fails.
  - `linux-test` runs the suites on Linux under Go 1.25, 1.26 and 1.27,
    and the race detector under 1.27.
  - `macos-test` is a single job, as macOS runners are scarce. It runs the
    suites and the race detector under Go 1.27, then the suites under
    1.26 and 1.25, stopping at the first failure. It installs the GNU
    userland and selects it through the build's
    `SED`/`GREP`/`SORT`/`XARGS` overrides.
  - `windows-test` runs the suites in a job for each Go version, and the
    race detector under 1.27.
  - `macos-test` and `windows-test` declare `needs:` on `vet` and
    `linux-test`, so a failure in either skips them.
- The Go versions in the workflows are updated by hand; `renovate.json`
  keeps Renovate off them.
- Workflows skip branches ending in `-wip`.

### Codecov Integration

Automated coverage reporting with monorepo support:

- **Codecov workflow** (`.github/workflows/codecov.yml`): Coverage collection
  and upload, through `make clean-coverage codecov`.
- `internal/build/make_codecov.sh` generates `codecov.sh`, the upload
  script, from the module index: one upload per module, each carrying the
  module's flag. There is no `codecov.yml`; Codecov detects the
  configuration itself.
- Supports both GitHub Actions and local coverage uploads.
- PR comments show coverage changes per module.

## Testing with GOTEST_FLAGS

The `GOTEST_FLAGS` environment variable allows flexible test execution by
passing additional flags to `go test`. This variable is defined in the
Makefile with an empty default value and is used when running tests through
the generated rules.

### Common Usage Examples

```bash
# Run tests with race detection
make test GOTEST_FLAGS="-race"

# Run specific tests by pattern
make test GOTEST_FLAGS="-run TestSpecific"

# Generate coverage profile (alternative to 'make coverage')
make test GOTEST_FLAGS="-coverprofile=coverage.out"

# Run tests with timeout
make test GOTEST_FLAGS="-timeout 30s"

# Combine multiple flags
make test GOTEST_FLAGS="-v -race -coverprofile=coverage.out"

# Run benchmarks
make test GOTEST_FLAGS="-bench=. -benchmem"

# Skip long-running tests
make test GOTEST_FLAGS="-short"

# Test with specific CPU count
make test GOTEST_FLAGS="-cpu=1,2,4"
```

### Integration with Coverage

While `make coverage` provides automated coverage collection across all
modules, you can use `GOTEST_FLAGS` for more targeted coverage analysis:

```bash
# Coverage for specific package with detailed output
make test GOTEST_FLAGS="-v -coverprofile=coverage.out -covermode=atomic"

# Coverage with HTML output
make test GOTEST_FLAGS="-coverprofile=coverage.out"
go tool cover -html=coverage.out
```

### How It Works

1. The Makefile defines `GOTEST_FLAGS ?=` (empty by default).
2. The generated rules use it in the test target:
   `$(GO) test -count=1 $(GOTEST_FLAGS) ./...`.
3. Any flags passed via `GOTEST_FLAGS` are forwarded directly to `go test`.

This provides a clean interface for passing arbitrary test flags without
modifying the Makefile, making it easy to run tests with different
configurations for debugging, coverage analysis, or CI/CD pipelines.

`test`, `race` and `coverage` all splice `GOTEST_FLAGS` into their
recipe, so make expands it first and the shell reads it after. Write a
`$` in a pattern as `$$`, and quote a pattern that holds shell syntax,
such as `|` or `(`, or spaces. From an interactive shell, wrap the whole
assignment in single quotes, or that shell expands `$$` to its own
process ID before make sees it:

```bash
make test GOTEST_FLAGS='-run "^TestSpecific$$" -v'
make coverage GOTEST_FLAGS='-run "^$$" -bench "^Benchmark(Foo|Bar)$$" -benchmem'
```

## Vetting with GOVET_FLAGS

The `GOVET_FLAGS` environment variable allows flexible `go vet`
execution by passing additional flags. This variable is defined in the
Makefile with a `-v` default and is used when running vet through the
generated rules.

### Vet Usage Examples

```bash
# Run vet quietly (drop the default -v)
make vet GOVET_FLAGS=

# Vet a single module
make vet-sync

# Cross-compile and vet every module for another platform
GOOS=windows make vet
GOOS=darwin make vet
```

### How GOVET_FLAGS Works

1. The Makefile defines `GOVET_FLAGS ?= -v`.
2. The generated rules use it in the vet target:
   `$(GO) vet $(GOVET_FLAGS) ./...`.
3. Any flags passed via `GOVET_FLAGS` are forwarded directly to
   `go vet`.

Because `go vet` compiles each package and its tests for the target
`GOOS` without running them, `make vet` doubles as a cross-platform
compile check.

## Important Notes

- Go 1.25 is the minimum required version.
- Each package maintains its own README.md and AGENTS.md.
- The Makefile dynamically generates rules for subprojects.
- Tool versions (golangci-lint, revive) are selected based on Go version.
- These are utility libraries: no business logic, only reusable helpers.
- Always use `pnpm` instead of `npm` for any JavaScript/TypeScript tooling.
- Follow existing patterns when adding new functionality.

## Linting and Code Quality

### Documentation Standards

When editing markdown files, ensure compliance with:

- **LanguageTool**: Check for missing articles ("a", "an", "the"), punctuation,
  and proper hyphenation of compound modifiers.
- **Markdownlint**: Follow standard Markdown formatting rules.
- **Line Length**: Keep prose at 80 characters or less; code blocks
  may extend to 120 (enforced by markdownlint).

### Common Documentation Issues to Check

1. **Missing Articles**: Ensure proper use of "a", "an", and "the".
   - ❌ "converts value using provided function"
   - ✅ "converts value using a provided function"

2. **Missing Punctuation**: End all list items consistently.
   - ❌ "Comprehensive coverage for generic functions is expected"
   - ✅ "Comprehensive coverage for generic functions is expected."

3. **Compound Modifiers**: Hyphenate when used as modifiers.
   - ❌ "capture specific stack frame"
   - ✅ "capture-specific stack frame"
   - ❌ "Open Source Software"
   - ✅ "Open-Source Software"

4. **Formal Language**: Use professional, precise wording.
   - ❌ "no big dependencies"
   - ✅ "no significant dependencies"

5. **Verb Forms**: Ensure verbs match their context and subjects.
   - ❌ "package dealing with network addresses"
   - ✅ "package which handles network addresses"

6. **List Structure**: Avoid starting list items with conjunctions.
   - ❌ "And our thin and simple LRU"
   - ✅ "Our thin and simple LRU"

### Writing Documentation Guidelines

When creating or editing documentation files:

1. **File Structure**:
   - Always include a link to related documentation (e.g., AGENTS.md should
     link to README.md).
   - Add prerequisites or setup instructions before diving into commands.
   - Include paths to configuration files when mentioning tools
     (e.g., revive.toml).

2. **Formatting Consistency**:
   - **Line Length**: Wrap prose lines at 80 characters; code blocks
     may extend to 120.
   - End all bullet points with periods for consistency.
   - Capitalize proper nouns correctly (JavaScript, TypeScript, Markdown).
   - Use consistent punctuation in examples and lists.
   - In "See also" sections, add colons after section headers and periods
     after all items.

3. **Markdownlint Compliance**:
   - Add blank lines before and after lists, code blocks, and headings.
   - End files with exactly one newline character.
   - Avoid spaces inside emphasis markers (use `_text_` not `_ text _`).
   - Follow all markdownlint rules; `make fmt` runs markdownlint with the
     repository configuration.

4. **Clarity and Context**:
   - Provide context for AI agents and developers alike.
   - Include "why" explanations, not just "what" descriptions.
   - Add examples for complex concepts or common pitfalls.

5. **Maintenance**:
   - Update documentation when adding new tools or changing workflows.
   - Keep the pre-commit checklist current with project practices.
   - Review documentation changes for the issues listed above.

### Pre-commit Checklist

1. **ALWAYS run `make tidy` first**, fixing ALL issues before committing:
   - Go code formatting and whitespace clean-up.
   - Markdown files checked with CSpell and markdownlint.
   - Shell scripts checked with ShellCheck.
   - If `make tidy` fails, fix the issues and run it again until it passes.
2. Verify all tests pass with `make test`.
3. Ensure no linting violations remain.
4. Update `AGENTS.md` to reflect any changes in development workflow or
   standards.
5. Update `README.md` to reflect significant changes in functionality or API.
6. Update package documentation if modifying package behaviour.
7. Verify package examples still compile and run correctly.

### Grammar and Style Checking

The project includes integrated grammar checking via LanguageTool:

```bash
# Run formatting and spell/shell checks
make tidy

# Run only grammar checks (Markdown files)
make check-grammar
```

LanguageTool runs through `pnpm dlx` when available. It checks the Markdown
documentation; CSpell is what also covers Go source. The following rules
are disabled for technical documentation compatibility:

- ARROWS (used in code examples).
- COMMA_PARENTHESIS_WHITESPACE (conflicts with Markdown links).
- EN_QUOTES (technical docs use straight quotes).
- EN_SPELLING_RULE, MORFOLOGIK_RULE_EN and MORFOLOGIK_RULE_EN_GB (spell
  checkers that flag technical terms; CSpell covers spelling).
- UPPERCASE_SENTENCE_START (conflicts with inline code).

The `.coderabbit.yaml` at the repository root mirrors these rules, and the
enabled ones, so CodeRabbit's own LanguageTool pass agrees with
`make check-grammar`. Keep `.coderabbit.yaml` and
`internal/build/languagetool.cfg` synchronised: a change to either belongs
in both.

Configuration files are located in `internal/build/`:

- `markdownlint.json`: Markdown formatting rules.
- `languagetool.cfg`: Grammar checking rules for British English.

## Release Process

For information about releasing packages and managing dependencies, see
[RELEASE.md](RELEASE.md). The mono-repo structure requires careful coordination
of releases due to internal dependencies between packages.

[building-coverage]: https://github.com/darvaza-proxy/core/blob/main/BUILDING.md#coverage-system-make_coveragesh

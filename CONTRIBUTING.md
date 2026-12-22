# Contributing

Thanks for contributing! The build files come from
[template-go](https://github.com/cloudfra/template-go) and are replaced on
every sync, so change them there.

## Before you push

Run the full presubmit suite, which mirrors what CI runs on every push and
pull request:

```bash
make presubmit
```

This downloads the pinned toolchain (`tools`), runs the full lint suite
(`lint`), builds every supported platform (`all`), and re-runs the tests
under the race detector to catch flakes (`test-deflake`).

## Running checks individually

While iterating, it's usually faster to run just the piece you're
changing:

```bash
make lint   # gofmt/go vet, gofumpt, golangci-lint, revive, hadolint,
            # actionlint, govulncheck, tflint/terraform fmt
make test   # unit test suite
make run    # build and run the serviceexample binary
```

The template's
[Common make targets](https://github.com/cloudfra/template-go#common-make-targets)
lists the rest.

## GitHub Actions workflows

Workflow YAML in this repo stays declarative: no inline scripts, and no
inline multi-line payloads. A step's `run:` invokes a committed file under
`scripts/` instead of embedding shell, and long text (job descriptions,
generated reports) belongs in a file referenced by path rather than inlined
as a YAML block scalar.

The reason is reviewability and debuggability: `actionlint` and
`shellcheck` only see what is inside `run:`, and a script under `scripts/`
can be run and fixed locally, while a heredoc buried in a workflow can
only be tested by pushing a commit.

The one workflow meant to be started by hand is
`create-temp-release.yaml`: commenting `/create-temp-release` on a pull
request (or running it from the Actions tab) builds a throwaway
`release.tar.gz` artifact for testing, kept for 1 day and published
nowhere. See the template's
[Temporary release builds](https://github.com/cloudfra/template-go#temporary-release-builds)
for what it builds and what the comment trigger does not do.

## Adding a new `cmd/` binary

Create a new directory under `cmd/` with a `main` package, e.g. `cmd/myapp/myapp.go`.
The build system picks it up automatically — no Makefile changes needed
to build it with `make`. To also cross-compile, package, or release it,
add its name to `ALL_APPS` in the `Makefile`.

## Coverage

Coverage is uploaded to Codecov from the default branch only, and its status
is informational (see `codecov.yml`).

Contributing to go-yaml
=======================

Thank you for your interest in contributing to go-yaml!

This document provides guidelines and instructions for contributing to this
project.


## Code of Conduct

By participating in this project, you agree to follow our Code of Conduct.

We expect all contributors to:

- Be respectful and inclusive
- Use welcoming and inclusive language
- Be collaborative and constructive
- Focus on what is best for both the Go and YAML communities


## How to Contribute


### Reporting Issues

Before submitting an issue, please:

- Check if the issue already exists in our issue tracker
- Use a clear and descriptive title
- Provide detailed steps to reproduce the issue
- Include relevant code samples and error messages
- Specify your Go version and operating system
- Use the `go-yaml` CLI tool described below


### Using the `go-yaml` CLI Tool

Use the `go-yaml` CLI to demonstrate YAML behavior in issues, pull requests,
and discussions when possible.
Include minimal input, the exact command, actual output, and the expected result.
Show the same example before and after a behavior change.
Include a small runnable Go program if the CLI cannot express the behavior.

Run `make cli` to build the pinned CLI against your library checkout, including
local library edits.
If `repos/go-yaml-cli` contains the pinned revision, Make can fetch it from there.
See [Reporting with the CLI](docs/reporting.md) for examples and version details.


### Using the Interactive TUI

Run `./go-yaml` without arguments, or use `./go-yaml --tui`, to open the
terminal workbench.
It lets you edit YAML input and compare up to twelve outputs with independent
formats and options, including tokens, events, nodes, and JSON.
Use it to investigate differences and prepare bug reproductions.

The TUI saves input, options, and cached output in `.go-yaml.yaml`.
You can attach a copy to an issue or pull request so others can open it with:

```bash
./go-yaml --session my-session.yaml
```

Choose **Show CLI cmd** from the application menu to copy the command for
the active output pane.
See the [full TUI guide](https://github.com/yaml/go-yaml-cli/blob/main/internal/tui/README.md) for shortcuts,
layouts, external editing, and session defaults.


### Coding Conventions

- Follow standard Go coding conventions
- Use `make fmt` to format your code
- Write descriptive comments for non-obvious code
- Add tests using [YAML fixtures](#testing) when possible
- Keep line length to 80 characters
- Use meaningful variable and function names
- Start doc and comment sentences on a new line
- Test your changes with the `go-yaml` CLI tool when working on parsing logic


### Commit Conventions

- No merge commits
- Commit subject line should:
  - Start with a capital letter
  - Not end with a period
  - Be no more than 50 characters


### Pull Requests

1. Fork the repository
1. Create a new branch for your changes
1. Make your changes following our coding conventions
   - If you are not sure about the coding conventions, please ask
   - Look at the existing code for examples
1. Write clear commit messages
1. Update tests and documentation
1. Submit a pull request


### Testing

**We strongly encourage writing tests as YAML cases in the existing
`testdata/` style.**
For bugs and behavior changes, turn the minimal CLI reproduction into a
regression case in the appropriate fixture file.
Prefer extending these fixtures when they can express the behavior.
Use a Go test when the case needs setup or assertions the fixture harness
cannot express, and explain that choice in the PR.

Start with a nearby case and follow that file's format and test handler:

- [testdata/decode.yaml](testdata/decode.yaml) for loading into Go values.
- [testdata/encode.yaml](testdata/encode.yaml) for marshaling and dumping.
- [testdata/node.yaml](testdata/node.yaml) for node behavior.
- [internal/libyaml/testdata/](internal/libyaml/testdata/) for processing stages;
  see the [fixture format](internal/libyaml/README.md#test-layout) and
  [focused test commands](internal/libyaml/README.md#running-tests).

For example, this existing case in `testdata/decode.yaml` names the behavior,
supplies YAML input and a target Go type, and states the expected value:

```yaml
- decode:
    name: string value in map[string]string
    yaml: 'v: hi'
    type: map[string]string
    want:
      v: hi
```

Fixture fields vary by test type, so use the file's header, nearby cases, and
corresponding Go handler as the source of truth.
Run `make test-main` for root-package fixtures or `make test-internal` for
internal-stage fixtures while developing, then run the full tests.

Run `make test` before submitting the PR.


## Development Process

- This project makes use of a GNU makefile (`GNUmakefile`) for many dev tasks
- The makefile doesn't use your locally installed Go commands; it auto-installs
  them, so that all results are deterministic
- Fork and clone the repository
- Make your changes
- Run tests, linters and formatters
  - `make fmt`
  - `make tidy`
  - `make lint`
  - `make lint-yaml`
  - `make test`
  - You can use `make check` to run all of the above
- Submit a [Pull Request](https://github.com/yaml/go-yaml/pulls)


### Using Your Own Go with the Makefile

We ask that you always test with the makefile installed Go before committing,
since it is deterministic and uses the exact same flow as the go-yaml CI.

We also realize that many Go devs need to run their locally installed Go
commands for their development environment, and might want to use them with
the go-yaml makefile.

If you need to use your own Go utils with the makefile, set `GO_YAML_PATH` to
the directory(s) containing them (either by exporting it or passing it to
`make`).

Something like this:

```bash
export GO_YAML_PATH=$(dirname "$(command -v go)")
make test
# or
make test GO_YAML_PATH=$(dirname "$(command -v go)")
```

**Note:** `GO-VERSION` and `GO_YAML_PATH` are mutually exclusive.
When `GO_YAML_PATH` is set, the makefile uses your own Go environment and
ignores any `GO-VERSION` setting.


### Using the Makefile Environment as a Shell

Sometimes you might want to run your own shell commands using the same binaries
that the makefile installs.

To get a subshell with this environment, run one of:

```bash
make shell
make bash
make zsh
make shell GO-VERSION=1.23.4
```



## Makefile Targets

The repository's makefile (`GNUmakefile`) provides a number of useful targets:

- `make test` runs all tests including yaml-test-suite tests
- `make test-main` runs just the unit tests
- `make test-internal` runs just the internal tests
- `make test-yts` runs just the yaml-test-suite tests
- `make test v=1 opts='-count=3'` runs the tests with options
- `make test GO-VERSION=1.23.4` runs the tests with a specific Go version
- `make test GO_YAML_PATH=/path/to/go/bin` uses your own Go installation
- `make shell` opens a shell with the project's dependencies set up
- `make shell GO-VERSION=1.23.4` opens a shell with a specific Go version
- `make fmt` runs `golangci-lint fmt ./...`
- `make lint` runs `golangci-lint run`
- `make lint-yaml` runs a pinned yamllint using uv from Makes
- `make tidy` runs `go mod tidy`
- `make clean` removes build artifacts and preserves the saved TUI session.
- `make distclean` also removes build caches, the CLI checkout, and the saved
  TUI session in `.go-yaml.yaml`.
  It saves local CLI commits outside remote-tracking branches in the parent Git
  directory under `cli-distclean-backups/`.


## Updating the CLI submodule

The CLI sources live in [yaml/go-yaml-cli](https://github.com/yaml/go-yaml-cli).
Use `make cli cli-ref=<tag-or-full-commit>` to try another published CLI
revision against this library checkout.
You can also use a full branch ref such as `refs/heads/main`, or run
`make cli-main` to build the CLI repo's latest `main`.
These builds leave the selected revision checked out and the pin unchanged.
A plain `make cli` returns the CLI checkout to the pin.

Use `make cli-update cli-ref=<tag-or-full-commit>` to test a published CLI
revision against this library checkout and stage the updated submodule pin.
Selecting a different revision requires a clean, detached CLI checkout.
For development in both repositories, use `make cli cli-dev=1` to build the
CLI checkout as-is, even when `cli-ref` is set.

The environment variables `GO_YAML_CLI_DEV` and `GO_YAML_CLI_REF` provide
defaults for `cli-dev` and `cli-ref`.
Explicit Make arguments take precedence.
If a source archive lacks the CLI files, use a Git checkout for CLI builds.

## Preparing a GitHub Release

Standalone CLI module releases are separate from library releases.

Write and review the announcement in `docs/releases/vVERSION.md`.
After the annotated tag is available on GitHub, run from the repository root:

```bash
make release v=4.0.0
```

Makes installs the GitHub CLI automatically.
Authenticate it with an account that can create releases in `yaml/go-yaml`.
The target requires an unprefixed stable version, a matching remote tag, and
nonempty release notes.
It creates an unpublished draft and prints its URL.
Review the rendered announcement on GitHub, then publish it as a stable release
marked **Latest**.
Run `make test-release` to check the target using a mock GitHub CLI.


## Getting Help

If you need help, you can:
- Open an [issue](https://github.com/yaml/go-yaml/issues) with your question
- Start a [discussion](https://github.com/yaml/go-yaml/discussions)
- Read through our [documentation](https://pkg.go.dev/go.yaml.in/yaml/v4)
- Check the [migration guide](docs/v3-to-v4-migration.md) if upgrading from v3
- Join our [Slack channel](https://cloud-native.slack.com/archives/C08PPAT8PS7)


## We are a Work in Progress

This project is very much a team effort.
We are just getting things rolling and trying to get the foundations in place.
There are lots of opinions and ideas about how to do things, even within the
core team.

Once our process is more mature, we will likely change the rules here.
We'll make the new rules as a team.
For now, please stick to the rules as they are.

This project is focused on serving the needs of both the Go and YAML
communities.
Sometimes those needs can be in conflict, but we'll try to find common ground.


## Thank You

Thank you for contributing to go-yaml!

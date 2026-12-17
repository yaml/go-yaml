# Agent guidance for go-yaml

- Read [CONTRIBUTING.md](CONTRIBUTING.md) and check `GNUmakefile` for current
  development and validation commands.
- Use [Reporting with the CLI](docs/reporting.md) to demonstrate YAML behavior
  when possible. Build with `make cli` and run `./go-yaml` against this checkout.
  For behavior changes, show the same input and command before and after the
  patch. Use a small Go reproducer for behavior the CLI cannot demonstrate.
- Prefer the existing [YAML testdata conventions](CONTRIBUTING.md#testing)
  for regression tests. Follow the fixture's header, nearby cases, and test
  handler. See the [stage fixture format](internal/libyaml/README.md#test-layout)
  and [focused test commands](internal/libyaml/README.md#running-tests).
- Follow the [commit conventions](CONTRIBUTING.md#commit-conventions).
  Keep changes scoped to the task and report the checks you ran.

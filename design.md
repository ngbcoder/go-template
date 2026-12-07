# Design — {{PROJECT_NAME}}

## Status

Template / scaffold. Nothing is implemented beyond the greeting example.

## Scope

Provide a small, dependency-free Go CLI that is pleasant to extend: clear
boundaries between entrypoint, CLI layer, and application logic; tests from
day one; CI that checks formatting, vetting, testing, and building.

## Decisions

|Decision|Choice|Why|
|-|-|-|
|Module layout|single module, `cmd/` + `internal/app/`|conventional, scales to a few commands without churn|
|Dependencies|standard library only|no supply chain or `go.sum` for a starter|
|Go version|1.27.4 (latest stable at creation)|match current toolchain; update on each template refresh|
|Tests|table-driven unit tests in `internal/app/`|cheap to extend, no test framework needed|
|Placeholders|double-brace `TOKEN` values substituted by `init.py`|works with GitHub's "Use this template" flow|

## Non-goals

- Configuration file loading and logging frameworks.
- Cobra or other CLI frameworks.
- Release/packaging automation — add it when the project needs it.

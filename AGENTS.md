# Agent instructions — {{PROJECT_NAME}}

## Shape of the code

- `main.go` is thin: parse nothing, decide nothing, just call `cmd.Execute`.
- `cmd/` owns argument parsing and user-facing output. No business logic here.
- `internal/app/` owns the actual logic. Keep it free of `os`, `flag`, and I/O
  where practical so it stays trivially testable.
- Never add an external dependency without a concrete reason; the standard
  library is the default choice.

## Style

- Run `gofmt` on every changed Go file.
- exported identifiers need doc comments; keep them one sentence.
- Prefer table-driven tests in `internal/app/`.
- Error strings start lowercase and carry no trailing punctuation.

## Workflow

- `go vet ./...`, `go test ./...`, and `go build ./...` must pass before commit.
- Update `design.md` when a decision changes; keep `README.md` user-focused.
- Placeholder tokens are resolved by `init.py` at instantiation time; keep
  literal names out of source files in the template.

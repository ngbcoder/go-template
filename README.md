# {{PROJECT_NAME}}

An opinionated Go CLI starter. Go 1.27.4, standard library only, no external
dependencies. `main.go` delegates to `cmd/`, which delegates to `internal/app/`.

## Use this template

1. Click **Use this template** on GitHub and create your repository.
2. Clone it and instantiate the placeholders:

   ```sh
   python init.py myapp --module github.com/you/myapp
   ```

   Pass `--app-name "My App"` if the display name should differ from the slug.
   Run `python init.py --help` for all options, or add `--dry-run` to preview.

3. Remove this section from the README once your project has a real name.

### Tokens

Tokens are written as a double-braced name (for example, the first name below).

| Token | Meaning | Default |
|-|-|-|
| `PROJECT_NAME` | lowercase project slug | `NAME` argument |
| `MODULE_PATH` | Go module path | `github.com/ngbcoder/{{PROJECT_NAME}}` |
| `APP_NAME` | display name | title-cased slug |
| `{{COPYRIGHT_HOLDER}}`, `{{YEAR}}` | license fields | GitHub user, current year |

## Layout

```
main.go                  entrypoint
cmd/root.go              argument handling
internal/app/            core logic + tests (not importable from outside)
init.py                  placeholder substitution tool
```

## Develop

```sh
gofmt -l .          # must print nothing
go vet ./...
go test ./...
go build ./...
go run . Ada        # Hello, Ada!
```

## License

MIT — see [LICENSE](LICENSE).

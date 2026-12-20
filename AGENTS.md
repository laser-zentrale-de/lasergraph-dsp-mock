# AGENTS.md

## Commits

Use [Conventional Commits](https://www.conventionalcommits.org/) for every commit:

```
<type>(<scope>): <summary>
```

- Types: `feat`, `fix`, `refactor`, `test`, `docs`, `build`, `ci`, `chore`
- Scope: the affected package, e.g. `tcpmock`, `logger`, `config`
- Breaking changes: `!` after the type/scope plus a `BREAKING CHANGE:` footer
  (e.g. renamed env variables)

Examples: `feat(udpmock): add UDP DSP mock`, `fix(tcpmock): log partial lines`.

## Adding a new mock

1. Create `internal/<name>mock/` (Go package name without underscores, e.g. `udpmock`).
2. Implement a type with `Start() error` (non-blocking, serves in the
   background) and `Close()`.
3. Provide `FromEnv()` reading settings via `internal/config` with an own
   env prefix (e.g. `UDP_HOST`, `UDP_PORT`) and sensible defaults.
4. Log only through `internal/logger` with a tag like `<name>:<port>`.
   Never reply unless the real device does.
5. Add tests in `internal/<name>mock/` using `logger.NewWithWriter` to
   capture output.
6. Register the mock in `main.go` by appending it to `mocks`.
7. Update `README.md` (configuration section), `compose.yaml` (env and ports),
   and the `ENV` defaults in `Containerfile`.
8. Run `gofmt -l .`, `go vet ./...`, and `go test ./...` before committing.

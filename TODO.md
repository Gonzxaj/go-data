# TODO — Security hardening

- [ ] Run `govulncheck ./...` in CI (or before every release).
- [ ] Add `go test -race ./...` to the test routine.
- [ ] Optional: add `gosec ./...` as a security linter.
- [ ] Keep the Go version (`go.mod`, `Dockerfile`) and the Alpine base image up to date.
- [ ] Security review of `internal/auth`, `internal/api` and client IP handling (`CF-Connecting-IP` trust).

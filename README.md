# dogfood-go

Intentionally vulnerable Go / modules app for exercising Deptex's Aegis task
agent on a Go project. Do not deploy.

- Pinned-vulnerable deps in `go.mod` (gin 1.7.0, yaml.v2 2.2.2 — both have published CVEs).
- `os/exec` command injection in `/ping`.

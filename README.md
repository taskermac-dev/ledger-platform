# ledger-platform

A Go repository with four independent modules and **no root `go.mod`**:

- `auth/`
- `billing/`
- `api/`
- `worker/`

Each folder is one level down and has its own `go.mod`. There is no single root module,
so `go test ./...` at the root finds nothing to test and no coverage file reaches Sonar
(the dashboard shows 0.0%).

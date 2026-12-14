# demo-go-nested-modules

A Go repository with four independent modules and **no root `go.mod`**:

- `auth/` — one level down
- `billing/` — one level down
- `services/api/` — two levels down
- `services/worker/` — two levels down

There is no single root module, so `go test ./...` at the root fails and no coverage
file reaches Sonar (the dashboard shows 0.0%).

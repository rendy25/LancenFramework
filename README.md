<p align="center">
  <img src="docs/assets/lc-logo.svg" width="760" alt="Lancen Framework — Reactive Full-Stack Framework" />
</p>

<h1 align="center">Lancen Framework (LC)</h1>

<p align="center">
  <strong>Native Go backend · Independent TypeScript frontend · Modular MVC</strong>
</p>

<p align="center">
  <img alt="Version 0.1.0-alpha.3" src="https://img.shields.io/badge/version-0.1.0--alpha.3-0891b2" />
  <img alt="Go 1.23 or later" src="https://img.shields.io/badge/Go-1.23%2B-00ADD8?logo=go&amp;logoColor=white" />
  <img alt="TypeScript" src="https://img.shields.io/badge/TypeScript-3178C6?logo=typescript&amp;logoColor=white" />
  <img alt="Node.js 22 or later" src="https://img.shields.io/badge/Node.js-22%2B-339933?logo=nodedotjs&amp;logoColor=white" />
  <img alt="Development preview" src="https://img.shields.io/badge/status-development%20preview-EAB308" />
</p>

<p align="center">
  <a href="#quick-start--windows-powershell">Quick start</a> ·
  <a href="#cli">CLI</a> ·
  <a href="#public-api-examples">API examples</a> ·
  <a href="#sql-terpadu">SQL Terpadu</a> ·
  <a href="docs/STATUS.md">Development status</a>
</p>

Development preview `0.1.0-alpha.3` — a working starting point across the six planned MVPs, **not** a complete release. LC Go uses Go's native `net/http`; LC Web uses a small independent TypeScript/DOM runtime. No Gin, Fiber or React is required. The Go module path targets this GitHub repository; the npm package is still local and has not been published.

## Roadmap

| Milestone | Component | Current state |
| --- | --- | --- |
| MVP 1 | LC Go — MVC, routing, DI | Initial core |
| MVP 2 | LC Query — centralized SQL | Initial core |
| MVP 3 | LC Web — reactive DOM and JSX | Initial core |
| MVP 4 | LC CLI — project and module generator | MVC/CRUD generators, dev watcher |
| MVP 5 | LC Enterprise — security and integration | Partial implementation |
| MVP 6 | LC Ecosystem — UI, benchmarks, tooling | Partial implementation |

See [development status](docs/STATUS.md) for implemented features, verified tests and limitations.

## Repository layout

```text
backend/     Go framework, query engine and enterprise primitives
frontend/    TypeScript reactive engine and JSX runtime
cli/         LC CLI and project templates
database/    Example DDL and DML
examples/    Full-stack demo
benchmarks/  Initial performance tests
docs/        Documentation and brand assets
```

## Quick start — Windows PowerShell

Requirements: Go 1.23+ (Go 1.25+ recommended for your environment), Node.js 22+, npm. Run from the extracted `LancenFramework` folder.

```powershell
# Build LC Web locally
cd frontend
npm install
npm run build
npm test
cd ..

# Test LC Go
 go test ./...
 go vet ./...

# Run the combined demonstration from the repository root
 go run ./examples/fullstack
```

Open http://127.0.0.1:8080. The demonstration renders a reactive counter and fetches a message from LC Go. The SQL registry endpoint `/api/queries` displays embedded query names without connecting to a database. If the port is occupied, set `$env:LC_PORT = '8081'` before running the demo. The example serves compiled frontend files relative to the repository root.

## CLI

```powershell
# Build from repository root
New-Item -ItemType Directory -Force bin | Out-Null
go build -o bin/lc.exe ./cli
.\bin\lc.exe version
.\bin\lc.exe doctor
$env:LC_FRAMEWORK_DIR = (Get-Location).Path
.\bin\lc.exe create sample --fullstack
```

From the generated project root (after adding the CLI to PATH):

```powershell
cd sample
lc g module users
lc g crud products
lc g query products
cd frontend
npm install
cd ..
lc dev --fullstack
```

Open http://127.0.0.1:5173/products. Vite proxies `/api` to port 8080. The generated CRUD example uses a concurrency-safe in-memory repository; data resets when the backend restarts. `lc g query products` creates five parameterized PostgreSQL SQL templates in `backend/app/query/products/`; it does not connect them to the CRUD example or create tables. New backend scaffolds include an embedded SQL registry. The automatic route registries are managed through explicit `// lc:imports` and `// lc:routes` markers. Existing alpha.2 projects require a small manual migration before using automatic registration.

`lc dev` detects backend, frontend or both from the current directory. Go file changes trigger a rebuild and process restart; failed builds retain the previous running server. Frontend HMR is provided by Vite (page reload may occur; no state-preserving LC HMR guarantee). `lc build`, `lc test`, `lc clean`, `lc doctor` and individual MVC generators are available. Generated frontend tests are TypeScript checks, not browser E2E. Local framework source and a built LC Web package are required, and npm access is needed for Vite. See [CLI guide](docs/CLI.md) for usage and migration.

For Linux/macOS use `go build -o bin/lc ./cli` and `./bin/lc` in place of the Windows commands.

## Public API examples

```go
import LC "github.com/rendy25/LancenFramework/backend/lc-go"

app := LC.New(LC.Config{Name: "Demo", Port: 8080})
LC.Put(app.DI, &HomeController{})
app.Get("/api/home", func(ctx *LC.Context) error {
    return LC.Find[*HomeController](ctx.DI).Index(ctx)
})
```

DI takes an explicit container so applications do not share controller state unintentionally. Controller singleton instances must be concurrency-safe. `app.Global` is an application-scoped registry frozen by `Run`; the package-level `LC.Global` is separate and must be frozen manually if used. Keep secrets in environment variables and request state in request context. Transient dependencies are caller-owned; circular DI dependencies and request-scope DI are not supported in this preview. Lifecycle hooks are synchronous on the backend. HTTP route registration and middleware setup must finish before serving requests.

```ts
import {LC} from '@lancen/web';
class HomeController extends LC.Controller {
  count = LC.rx(0);
  increment() { this.count.value++; }
}
```

`LC.obx` tracks observable reads and replaces its own subtree; it is not a keyed reconciliation engine. JSX uses the custom `@lancen/web/jsx-runtime`. The renderer supports a subset of HTML and treats child text as text. Do not allow untrusted tag names, props, styles, or URLs. A comprehensive XSS review and accessibility work are still required.

## SQL Terpadu

`backend/lc-query` provides a named SQL registry loaded from `fs.FS` (including `embed.FS`), parameterized `Exec` and generic `Query` with an explicit scanner, and a `database/sql` transaction wrapper. See `examples/fullstack/query/users/get_all.sql`, and separate example PostgreSQL DDL/DML in `database/`.

Use a registered database/sql driver (for PostgreSQL, pgx/stdlib; for MySQL, go-sql-driver/mysql) in your application. Drivers are not bundled; no database server was connected in the provided tests. Placeholder syntax must match the driver. There is no automatic model mapping, migration runner, multi-database registry, replica routing, or query builder yet. SQL strings must come from trusted source files, never interpolated untrusted input.

## Enterprise and production limits

The optional `lc-enterprise` package implements bounded in-memory bearer sessions, role enforcement, security headers, a basic global rate limiter and a health endpoint. Token issuance is a primitive, not a login system. Sessions are single-process and unsuitable as a production distributed session store. TLS termination, trusted proxy policy, CSRF when using cookies, real identity verification, Redis, JWT/OIDC, gRPC, audit, observability, idempotency and other planned integrations remain unimplemented. Do not use the preview for financial or sensitive production workloads.

## Testing & benchmarks

```powershell
go test ./...
go vet ./...
go test -race ./backend/...
go test -bench=. -benchmem ./benchmarks
cd frontend
npm test
```

The Go benchmark is a local HTTP handler microbenchmark, not a network load test, and is not suitable to claim framework superiority. See `docs/STATUS.md` for verified results and remaining work.

### Fix in 0.1.0-alpha.1 — Vite development JSX

LC Web now exports `@lancen/web/jsx-dev-runtime` (`jsxDEV`, `Fragment`, and JSX declarations), in addition to the production JSX runtime. Existing applications do not need to be regenerated. Rebuild the framework frontend with `npm run build` in `frontend/`, then run `npm install` in the generated frontend and restart Vite with `npm run dev -- --force`. If the installed package is stale, remove that application's `node_modules` and reinstall (keep its lockfile initially). Check that the application's `@lancen/web` file dependency points to the updated framework frontend directory.

## License and contribution status

A public source repository does not by itself grant an open-source license. The maintainer has not yet finalized the license. Do not assume permission to redistribute or modify the project until a license is added.

### Alpha.3 CLI and developer experience

See [CHANGELOG.md](CHANGELOG.md) and [development status](docs/STATUS.md) for verified changes and remaining limitations.

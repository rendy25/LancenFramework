# Development status — 0.1.0-alpha.3

| MVP | Working initial slice | Remaining release requirements |
| --- | --- | --- |
| 1 LC Go | Native HTTP, method/path router, MVC base types, response, JSON bind, error recovery, middleware, application DI, global parameters, timeout, basic shutdown | Request-scoped DI, circular-dependency detection, stronger lifecycle semantics, full validator/config, XML/HTML response API, more security and concurrency tests |
| 2 LC Query | Named SQL registry, embed demo, parameterized execution, explicit typed scanner, transaction wrapper, DDL/DML examples | Real DB integration tests, driver integration, migration/seeder CLI, mapping, pagination, multi-DB/replicas, monitoring |
| 3 LC Web | TypeScript reactive variables, effect, computed, batch, watch, DOM, custom JSX, DI, MVC, basic routing and Fetch client | Browser E2E, forms, storage, route params, keyed DOM updates, lifecycle/async error hardening, XSS review |
| 4 LC CLI | Version, doctor, create, backend/frontend MVC generators, automatic registration, in-memory CRUD, SQL templates, full-stack dev, Go rebuild/restart, root commands | Actual Vite E2E, native Windows dev testing, persistent CRUD, YAML configuration, upgrade, migration commands, published binaries |
| 5 LC Enterprise | In-memory sessions/RBAC, rate limiter, headers, health | Distributed session/cache, Redis, JWT/OIDC, gRPC, WebSocket/SSE, jobs, security controls, tracing, metrics, audit |
| 6 LC Ecosystem | Four basic UI components, sample app, microbenchmarks, README, status documentation | Full UI library, DevTools, reproducible cross-framework benchmarks, CI/CD, security audit, accessibility, published packages, stable release |

## Verified in build environment (alpha.2)

- Go 1.23.2 on Linux: build, unit tests, vet and race detector passed.
- Node 22.16.0 / TypeScript 5.8.3: eight tests passed, including JSX export, reactive updates, lifecycle, circular dependency and mount recovery with mocked DOM.
- CLI full-stack generation and generated backend compilation passed, including a generated users module. Frontend package JSON parsed successfully.
- Go DI does not yet detect circular graphs. Close requires quiescent requests and dependency initialization; on shutdown timeout the caller must manage final cleanup.
- SQL First uses database/sql with explicit scanner; actual PostgreSQL tests are pending.
- GitHub Actions configuration is included but has not run remotely. Windows and Vite browser tests are not verified here.

All six MVPs remain partial. This candidate is not a stable release.

## Alpha.3 validation

- Go build, vet, tests and race detector; generated CRUD HTTP regression tests and overwrite protection.
- LC Web existing eight tests and generated frontend TypeScript checks.
- Linux backend watcher verified against an actual HTTP service on a temporary port, including restart and shutdown.
- Windows AMD64 CLI cross-build.
- Vite installation/build and full-stack browser E2E pending: npm dependencies unavailable in offline build environment. CI configured, not run remotely.

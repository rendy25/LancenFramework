# Development status — 0.1.0-alpha.1

| MVP | Working initial slice | Remaining release requirements |
| --- | --- | --- |
| 1 LC Go | Native HTTP, method/path router, MVC base types, response, JSON bind, error recovery, middleware, application DI, global parameters, timeout, basic shutdown | Request-scoped DI, circular-dependency detection, stronger lifecycle semantics, full validator/config, XML/HTML response API, more security and concurrency tests |
| 2 LC Query | Named SQL registry, embed demo, parameterized execution, explicit typed scanner, transaction wrapper, DDL/DML examples | Real DB integration tests, driver integration, migration/seeder CLI, mapping, pagination, multi-DB/replicas, monitoring |
| 3 LC Web | TypeScript reactive variables, effect, computed, batch, watch, DOM, custom JSX, DI, MVC, basic routing and Fetch client | Browser E2E, forms, storage, route params, keyed DOM updates, lifecycle/async error hardening, XSS review |
| 4 LC CLI | Version, doctor, create backend/frontend/fullstack, Go module scaffolding, basic run/dev/build/test wrappers | Frontend module generator, automatic route registration, CRUD/query generation, hot reload for Go, fullstack process orchestration, migration commands, published binaries |
| 5 LC Enterprise | In-memory sessions/RBAC, rate limiter, headers, health | Distributed session/cache, Redis, JWT/OIDC, gRPC, WebSocket/SSE, jobs, security controls, tracing, metrics, audit |
| 6 LC Ecosystem | Four basic UI components, sample app, microbenchmarks, README, status documentation | Full UI library, DevTools, reproducible cross-framework benchmarks, CI/CD, security audit, accessibility, published packages, stable release |

## Verified in build environment

- Go 1.23.2 / Linux amd64: `go test ./...` and `go vet ./...` completed successfully (backend/core, SQL registry, enterprise role tests).
- TypeScript 5.8.3 / Node 22.16.0: `npm test` completed successfully (3 tests: reactive batch and disposal, dynamic dependency, DI lifecycle).
- CLI `create demo --fullstack` and backend `g module users` executed successfully; both generated backend states compiled with `go test ./...`.
- Demo HTTP endpoints `/api/hello`, `/api/queries`, `/lc/index.js` returned expected content on port 18881 after port 8080 was found occupied in the build environment.
- Browser headless rendering could not be confirmed; no database connection, npm/Vite scaffold dependency installation, Windows execution, external service or production security tests were completed. No benchmark claims are made.

All six MVPs have an initial code slice; none should be marked fully complete against the original acceptance criteria. The API may change before the stable release.

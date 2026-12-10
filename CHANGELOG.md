# Changelog

## 0.1.0-alpha.2 — Core stabilization (candidate)

- LC Go: consistent failed singleton initialization, isolated app parameters on request context, PUT/PATCH/DELETE helpers, JSON panic recovery, IPv6-safe addresses, SIGTERM shutdown support and best-effort singleton cleanup.
- LC Query: reject partially loaded SQL registries and add typed `First` helper (`sql.ErrNoRows` for an empty result).
- LC Web: idempotent controller disposal, consistent failed initialization, circular dependency detection, cleanup on failed mount, app remount and route teardown.
- LC CLI: version bump and GitHub module path update; local framework source remains required.
- Add Linux/Windows CI and regression tests.

### Remaining limitations

Go DI still requires acyclic dependency graphs; close only after requests and initialization have stopped. Request-scoped DI, actual database tests, browser E2E, generated Vite build on this host, automated route registration, Redis and gRPC are not complete. No production-readiness or performance claim.

## 0.1.0-alpha.1

- Add JSX development runtime and package export for Vite development mode.

# LC CLI — alpha.3

## New project

Build the framework frontend (`cd frontend; npm install; npm run build`) and CLI (`go build -o bin/lc.exe ./cli` from framework root). Set `LC_FRAMEWORK_DIR` to the root of the local framework checkout, and put `bin` on PATH.

```sh
lc create sample --fullstack
cd sample
lc g module users
lc g crud products
lc g query products
cd frontend
npm install
cd ..
lc dev --fullstack
```

Open `/` and `/products` at http://127.0.0.1:5173. Backend at http://127.0.0.1:8080. GET `/api/users` and GET/POST `/api/products`, GET/PUT/DELETE `/api/products/{id}`. JSON body `{"name":"Desk"}` for create/update. The CRUD repository is in-memory, not production persistence; restart resets data. The SQL files are PostgreSQL examples and not wired into the demo. Register your own database driver/schema before using them.

## Commands

| Command | Behavior |
| --- | --- |
| `lc g module NAME` | MVC, service, repository (Go), automatic bindings/routes |
| `lc g crud NAME` | Backend REST CRUD, plus UI if run at full-stack root |
| `lc g controller/model/view/binding/service NAME` | Individual scaffold, manual wiring |
| `lc g repository NAME` | Backend repository stub |
| `lc g query NAME` | Five native parameterized SQL templates |
| `lc dev --fullstack` | Backend build/watch and frontend Vite, Ctrl+C stops both |
| `lc dev` | Automatically selects local backend/frontend or both |
| `lc build` / `lc test` | Runs Go and/or npm commands; frontend test is type checking |
| `lc clean` | Deletes backend `bin`, frontend `dist` and `node_modules/.vite`; keep custom artifacts elsewhere |
| `lc doctor` | Reports tool versions, optional protobuf tools, local framework and JSX runtime |

Use `--backend` or `--frontend` for a single side when generating modules from the full-stack root. CRUD and SQL/repository require backend. Names must use lowercase ASCII letters/digits, start with a letter, and cannot be `home` or Go keywords. Existing files are never overwritten by generators; managed registries are edited using explicit markers. Do not edit the same project concurrently with another generator; rollback after write failure is best-effort. Individual stubs do not register routes. The dev watcher scans Go, module, SQL, HTML and template files, excluding dependency/build folders; it builds before restarting, with a brief restart gap. Changes in the external framework checkout are not watched. Vite handles frontend changes; LC-specific state-preserving HMR is not implemented. Windows process-tree termination is best-effort using taskkill and requires native testing.

## Migrating an alpha.2 application

Do not overwrite existing application files. Commit or back up your app first. The safest approach is to generate a fresh alpha.3 project next to the old one and copy over your custom modules. Alternatively, create these registries manually:

- Backend `app/routes/app_pages.go`: package `routes`, imports LC and existing home binding/controller, one `// lc:imports` comment inside import block, `func Register(app *LC.App)` containing existing registrations and one `// lc:routes` comment. Update `main.go` to call `routes.Register(app)` instead of duplicate registrations.
- Frontend `src/app/routes/app_pages.ts`: import LC, Page and existing home classes, one `// lc:imports` comment at top level, `export const AppPages: Page[] = [...]` with one `// lc:routes` comment inside the array. Update `main.tsx` to use `LC.App({pages: AppPages})`. Preserve your existing routes, guards and initial binding.
- For exact examples see `cli/templates/backend/app/routes/app_pages.go.tmpl` and `cli/templates/frontend/src/app/routes/app_pages.ts.tmpl`. Substitute your actual Go module path. New SQL registry template can be copied manually if desired.
- Rebuild framework frontend and reinstall the app dependency; confirm the local `file:` path points to the new checkout.

## Limitations

No automatic migration of older route files, `lc upgrade`, YAML config, database migrations, published npm package, automated releases or production security claims. `lc dev --fullstack` requires installed Vite dependencies; ports are default 8080/5173. Real Vite production build/browser E2E and Windows process supervision require validation outside the offline Linux environment.

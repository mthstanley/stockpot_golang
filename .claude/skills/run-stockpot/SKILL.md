---
name: run-stockpot
description: Start, run, drive and screenshot the stockpot app (Go API + Vite React frontend + Postgres in Docker). Use when asked to run or start stockpot, take screenshots of its pages (light/dark), check a UI change in a real browser, smoke-test the meal plan pages end to end, or seed a demo user.
---

Start the Go API and the Vite dev server, then drive the app in the installed
Google Chrome with `.claude/skills/run-stockpot/driver.mjs` (playwright-core).
The driver signs in as a local `demo` user, takes screenshots in light and dark
mode, and can run the meal plan flow end to end with assertions.

All paths are relative to the repo root. Verified on macOS with Docker
Desktop, Go, Node 23 and Google Chrome installed. Not tried on Linux: the
driver needs a Chrome it can launch (`channel: "chrome"`).

## Setup (once)

```bash
npm install                                            # app deps (root workspace)
npm install --prefix .claude/skills/run-stockpot       # driver deps: playwright-core only
```

The driver has its own `package.json` so it never touches the app's
dependencies. It does not download a browser; it uses the installed Chrome.

## Run (agent path)

Start both servers in the background. `make run` starts Postgres in Docker,
runs migrations, then serves the API on `:8080`.

```bash
mkdir -p .claude/skills/run-stockpot/out
make run > .claude/skills/run-stockpot/out/api.log 2>&1 &
(cd frontend && npx vite --port 5173 --strictPort > ../.claude/skills/run-stockpot/out/ui.log 2>&1 &)
for i in $(seq 90); do node .claude/skills/run-stockpot/driver.mjs check >/dev/null 2>&1 && break; sleep 1; done
node .claude/skills/run-stockpot/driver.mjs check
```

`check` must print `200` for all three: the UI, the API through the Vite
`/api` proxy, and the API directly.

Then drive it:

```bash
node .claude/skills/run-stockpot/driver.mjs flow                    # meal plan e2e + screenshots, exits 1 on failure
node .claude/skills/run-stockpot/driver.mjs shot /recipes           # any route, signed in, light + dark
node .claude/skills/run-stockpot/driver.mjs shot / home --signed-out
SCHEMES=dark node .claude/skills/run-stockpot/driver.mjs shot /mealplans/create
```

Screenshots land in `.claude/skills/run-stockpot/out/<name>-<scheme>.png`
(gitignored). **Open them and look**; an empty page means a failed fetch, so
also read the `console errors:` line the driver prints last.

| command | what it does |
|---|---|
| `check` | Status of UI, proxied API, direct API. Fails if any is not 200. |
| `setup` | Makes sure user `demo` / `demo-password` exists and owns 5 seed meal plans. Safe to rerun. |
| `shot <route> [name] [--signed-out]` | Runs `setup`, signs in, saves a full-page screenshot of `<route>` per scheme. |
| `flow` | `setup`, then per scheme: navbar link hidden signed out / shown signed in, list, search "week", create, edit (rename + clear notes), delete via confirm. Screenshots each page. Plans it creates are deleted at the end. |

Env overrides: `SCHEMES=light|dark|light,dark`, `OUT=<dir>/`, `BASE` (UI,
default `http://localhost:5173`), `API` (default `http://localhost:8080`).

Stop both servers:

```bash
lsof -ti:8080 -sTCP:LISTEN | xargs kill; lsof -ti:5173 -sTCP:LISTEN | xargs kill
```

Postgres keeps running in Docker (container `stockpot_golang-postgres-1`).

## Run (human path)

```bash
make dev    # API on :8080 + Vite on http://localhost:5173. Ctrl-C to stop.
```

`driver.mjs` works against `make dev` too (`check` passes); the agent path just
keeps separate logs and lets you restart one server without the other.

## Test

```bash
make test-frontend   # vitest + jsdom
make lint-frontend   # eslint + prettier --check
make test-go
```

## Gotchas

- **Don't pass flags through the root `npm run dev`.** It is `npm run dev -ws`,
  and `npm run dev -- --port 5173` reaches Vite as `vite 5173`: Vite treats
  `5173` as its root folder and every URL, including `/api/*`, returns 404. Start
  Vite from `frontend/` with `npx vite --port 5173 --strictPort` as above.
- **Sign-in is at `/users/signin`**, not `/signin` (also `/users/signup`,
  `/users/signout`).
- **The API has two addresses.** The browser calls `/api/...` on `:5173`, and
  Vite strips the prefix and forwards to `:8080`. Scripts calling the Go server
  directly use `http://localhost:8080/recipe`, with no `/api`.
- **`POST /user` with a username that exists returns 500**, not 409. To get a
  user idempotently, try `POST /user/token` (basic auth) first and create only
  on 401. `driver.mjs setup` does this.
- **Edit forms fill in after a fetch.** `react-hook-form` default values come
  from `getMealPlan`/`getRecipe`, so wait for the input to have its value
  before typing into it, or your text gets replaced.
- **Delete uses `window.confirm`.** Playwright auto-dismisses dialogs, so a
  click on Delete does nothing unless you `page.once("dialog", d => d.accept())`.
- **Seeding recipes with raw SQL needs `search_vector`.** No trigger maintains
  it; the app sets it on save. Rows inserted directly won't show in search
  until you run the `UPDATE` from
  `db/migrations/20261111223613_add_recipe_search_column.sql` on them.
- **zsh doesn't split unquoted variables.** `P="docker exec ... psql"; $P -c ...`
  fails with `command not found`. Use a function: `q(){ docker exec
  stockpot_golang-postgres-1 psql -U postgres -d stockpot -c "$1"; }`.

## Troubleshooting

- **`check` shows `UI ... -> 404`**: Vite was started through the root
  `npm run dev -- ...` (see Gotchas). Kill `:5173` and start it from `frontend/`.
- **`page.fill: Timeout 30000ms exceeded` waiting for `#username`**: wrong
  sign-in path; it's `/users/signin`.
- **`check` shows `down` for the API**: `make run` is still starting Postgres or
  migrating, or failed. Read `.claude/skills/run-stockpot/out/api.log`; it is
  ready at `API listening on 0.0.0.0:8080`.

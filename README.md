# Borealis

A personal blog and portfolio site — built with a **Go (Gin)** backend and a **React + TypeScript** frontend.

## Project Structure

```
borealis/
├── backend/            # Go API server
│   ├── cmd/server/     # Entry point
│   ├── internal/       # Application logic (handler, service, repository, model, middleware)
│   ├── pkg/            # Shared packages (database, jwt, logger, migration, response, slug)
│   ├── migrations/     # SQL migration files
│   ├── scripts/        # Integration test scripts
│   └── data/           # Runtime data (SQLite DB, uploads, seed)
├── web/                # React SPA
│   ├── src/
│   │   ├── pages/      # Home, Article, Archive, Projects
│   │   ├── components/ # UI components
│   │   ├── layouts/    # Shell layout with sidebar, titlebar, statusbar
│   │   ├── services/   # API client & hooks
│   │   └── types/      # TypeScript type definitions
│   └── public/
├── prototype/          # HTML design prototypes
└── docs/               # Roadmap and design docs
```

## Tech Stack

| Layer       | Technology                                          |
|-------------|-----------------------------------------------------|
| Frontend    | React 19, TypeScript, Tailwind CSS, Framer Motion   |
| Backend     | Go 1.26, Gin, GORM, SQLite                         |
| Auth        | JWT (golang-jwt)                                    |
| Testing     | testify (Go), React Testing Library (frontend)      |

## Quick Start

### Backend

```bash
cd backend
cp .env.example .env   # Edit as needed
go run ./cmd/server
```

The server starts at `http://localhost:8080`.

### Frontend

```bash
cd frontend
pnpm install
pnpm dev
```

The dev server runs at `http://localhost:3000` and proxies `/api` and `/uploads`
to the backend at `http://localhost:8080` (see `frontend/vite.config.ts`).

pnpm is the package manager of record (`packageManager` in `package.json`);
`npm install` and `npm run dev` work too if you prefer npm.

For a production build:

```bash
pnpm build   # outputs frontend/dist
```

Point `VITE_API_BASE_URL` at a different API origin if the frontend and backend
are not served from the same host; it defaults to `/api` (same-origin).

## Lab (Go WebAssembly apps)

`/lab` is a shelf of self-contained Go WebAssembly apps. Each app is a zip bundle
uploaded from the admin panel and mounted at `/lab/<slug>` inside a sandboxed
iframe.

### Why iframe, not direct mounting

Go's `wasm_exec` runtime cannot be torn down — once `go.run()` starts it never
returns, and React unmounting a component does nothing to stop it. An iframe is
the browser's native destroy mechanism: navigating away actually ends the
runtime. Two independent Go runtimes **can** coexist in one page (verified), but
they leak on unmount, so iframe wins.

### Routes

| Route | Auth | Purpose |
|---|---|---|
| `GET /api/lab/apps` | public | Enabled apps only |
| `GET /api/lab/relay?channel=x` | public | Generic WebSocket relay |
| `GET /labapp/<slug>/*` | public | App assets (enabled apps only) |
| `GET /api/admin/lab/apps` | admin | List with metadata |
| `PUT /api/admin/lab/apps/:id` | admin | Enable/disable, rename |
| `POST /api/admin/lab/apps` | **owner** | Upload zip bundle |
| `DELETE /api/admin/lab/apps/:id` | **owner** | Delete record + directory |

Upload and delete are owner-only: uploaded wasm runs arbitrary code under your
domain. Enabling is a separate action because new apps default to **disabled** —
upload and go-live are deliberately two confirmations.

`/labapp/` is a distinct prefix from `/lab/` because `/lab` and `/lab/:slug` are
React routes; sharing one prefix makes it impossible for the gateway to tell a
SPA page request from an asset request.

### Two app directories

| Env | Default | Purpose |
|---|---|---|
| `LAB_APPS_DIR` | `./data/lab` | Writable; admin uploads install here |
| `LAB_BUILTIN_APPS_DIR` | (empty) | Read-only; builder output, e.g. `/app/builtin-lab` |

The static server checks the writable dir first, then the builtin one. Two dirs
exist because a single one can't be both: builtin apps shouldn't need an upload
to appear, and uploads must land on a persistent volume rather than inside a
build context. Deleting an app only removes the record and the writable copy.

### The relay

`/api/lab/relay` is a generic in-memory message relay: it forwards whatever it
receives on a channel to every other connection on that channel. It has no
database, no auth, and no business logic — rooms are created with the first
connection and **deleted when the last one closes**, which is what makes the
chat-room semantics work without any persistence.

Limits (per connection): 32 KiB message size, 64 connections per room,
5 s write timeout. Room lifecycle is logged (`lab relay join` / `leave` /
`room destroyed`) so the "destroyed on last disconnect" claim is observable.

### Bundled apps

- **`hello`** — minimal smoke test that the whole path works (wasm boots,
  iframe loads, Go can drive the DOM).
- **`astro`** — 天体物理模拟：WebGL real-time null-geodesic integrator. Panel switches
  between Schwarzschild black hole, Kerr black hole (weak-field Lense-Thirring frame
  dragging + spin-dependent ISCO) and a neutron star (surface at 1.7Rs instead of a
  horizon). An optional second black hole superposes a second Schwarzschild deflection
  to show mutual lensing and double shadows. Lensing, photon ring and Doppler-shifted
  accretion disk are computed per pixel, not faked. Drag to orbit, wheel to zoom.
- **`chat`** — anonymous real-time chat. No database, no history: a new visitor
  sees nothing that was said before, and the room vanishes with the last
  connection. Identity is a client-generated random 4-hex ID, shown as
  `访客 a3f2`; it distinguishes messages but is not authentication — anyone can
  forge it. Messages are rendered with `textContent`, never `innerHTML`.
- **`snake`** — 贪吃蛇 on `<canvas>`. Shows what CSS variables cannot do: the 2D
  context needs concrete colors, so it reads the theme each frame via
  `getComputedStyle`. Also demonstrates the rAF-driven game loop with
  frame-rate-independent stepping.
- **`doom`** — Wolfenstein-style pseudo-3D raycaster: DDA raycasting, procedural
  wall textures, sprite enemies with z-buffer occlusion, melee AI, shooting and
  a kill counter. Renders 320×200 into an `ImageData` buffer pushed to canvas
  once per frame — the most demanding app so far, and a good wasm stress test.

### Loading feedback

Apps are 2–4 MB, so the host covers the iframe with a loading overlay until the
app posts `{type: 'borealis:lab-ready'}`. That signal is required because
`iframe.onLoad` only means the HTML document arrived — the wasm is usually still
downloading at that point.

Note the site's boot animation (`BootScreen`, ~2.4 s) plays on full page loads
and covers the first paint, so the overlay is mostly visible when navigating to
an app **within** the SPA.

### App template baseline

Apps scaffolded by `labtool new` start with three things that would otherwise be
re-invented per app (details in [lab/README.md](lab/README.md)):

- **Transparent background** — `html/body` are `transparent`; only panels carry a
  translucent backdrop. The host iframe is `bg-transparent` to match, so the
  site wallpaper shows through.
- **Theme following** — the iframe is a separate document and cannot inherit
  `html.dark`, so the host injects the theme twice: `?theme=` in the URL for the
  first paint, and a `postMessage` for live changes when the user switches theme.
- **Shared CSS variables** — `--lab-surface` / `--lab-text` / `--lab-accent` with
  light and dark values taken from the site palette, so apps don't look like a
  different product.

### Building an app

Apps live in `lab/apps/<name>/` (a Go `main` package with `//go:build js && wasm`
plus an `index.html`). All building goes through `lab/cmd/labtool`, which is the
same code the container runs — see [lab/README.md](lab/README.md) for the
conventions an app must follow.

```bash
cd lab
go run ./cmd/labtool new my-app      # scaffold from _template/
go run ./cmd/labtool build my-app
go run ./cmd/labtool package my-app  # zip for uploading via the admin panel
```

**In Docker (no local Go needed):**

```bash
docker compose --profile build build lab-builder             # first time / after a Go bump
docker compose --profile build run --rm lab-builder          # build all apps
docker compose --profile build run --rm lab-builder chat     # build one app
```

The `lab-builder` service writes to the `borealis_lab_builtin` volume, which the
`app` container mounts read-only at `/app/builtin-lab`. On startup the backend
**registers any app it finds there** — new records start `enabled=false`, and
existing records are never overwritten (so your name/enabled edits survive
restarts).

Deleting a builtin app and restarting re-registers it. Note that `slug` carries a
plain unique index that does *not* include `deleted_at`, so a soft-deleted row
still occupies its slug; the sync handles this by reviving the old row rather
than failing on the constraint.

Local builds land in `backend/data/lab/` (`LAB_APPS_DIR`), the same directory the
admin upload flow installs into. Output goes there and **not** into
`frontend/public/`: app assets are served by the backend so that `enabled` is
enforced — putting them under `public/` would bypass the DB and leak disabled apps.

### Security notes (read before deploying)

- The iframe uses `sandbox="allow-scripts allow-same-origin"`. Both flags are
  required for the app to even fetch its own wasm, and together they mean the
  app **can** read your site's `sessionStorage`. The sandbox is therefore *not* a
  security boundary; the boundary is that only an owner can upload.
- Uploaded bundles are validated for: zip path traversal, decompressed size
  limits (< 50 MiB, ≤ 256 entries), `\0asm` magic, and the presence of a Go
  `go:buildid` section. None of that makes the code trustworthy — it only rejects
  obviously broken bundles.
- The relay accepts any origin (`InsecureSkipVerify`) because the deployment
  hostname isn't known at build time. Restrict it via `OriginPatterns` if you
  need to.
- Adding a CSP later requires `script-src 'wasm-unsafe-eval'`, or every app will
  fail to instantiate.

## Deployment

The stack is two containers:

```
gateway (openresty, publishes GATEWAY_PORT)
  ├─ static site   ← frontend build baked into the image (/var/www/borealis-web)
  ├─ /api/         → app:8080
  ├─ /uploads/     → app:8080
  └─ /rss.xml      → app:8080
app (Go API + SQLite, internal only)
```

The frontend is compiled inside the gateway image (multi-stage build), so the
host only needs Docker — no Node or pnpm required.

```bash
cp .env.example .env   # fill in JWT_SECRET and DEFAULT_ADMIN_PASSWORD
docker compose up -d --build
```

Then open `http://localhost:8527` (or whatever `GATEWAY_PORT` is set to).

Notes:

- `JWT_SECRET` and `DEFAULT_ADMIN_PASSWORD` are required; compose refuses to
  start without them rather than falling back to the placeholder values.
- `BASE_URL` must be the address users actually visit — it is used to build the
  links inside the RSS feed.
- Data lives in the `borealis_data` and `borealis_uploads` volumes.
- After editing `openresty/nginx.conf`, run `docker compose restart gateway`.

## API

The backend exposes:

- **Public API** — site info, navigation, posts, projects, archive, tags, RSS
- **Admin API** — authenticated endpoints for content management (articles, projects, tags, assets, site config)

See `docs/api-contract.md` for the full contract.

## License

MIT

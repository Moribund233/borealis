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

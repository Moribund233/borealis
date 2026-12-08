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

## API

The backend exposes:

- **Public API** — site info, navigation, posts, projects, archive, tags, RSS
- **Admin API** — authenticated endpoints for content management (articles, projects, tags, assets, site config)

See `docs/api-contract.md` for the full contract.

## License

MIT

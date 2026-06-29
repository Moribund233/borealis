# Borealis React Frontend Design

## Overview

Personal tech blog/portfolio frontend built with React 19 + TypeScript, implementing a dark IDE-themed design from HTML prototypes. Four pages: Home, Article, Archive, Projects.

## Tech Stack

| Layer | Choice |
|-------|--------|
| Framework | React 19 + TypeScript |
| Build | Create React App (react-scripts 5) |
| Routing | react-router-dom v7 |
| Styling | Tailwind CSS (custom dark theme) |
| Data Fetching | TanStack Query (React Query) |
| Animation | Framer Motion |
| Package Manager | npm |

## Project Structure

```
src/
├── config/
│   ├── constants.ts       # All configurable text/content
│   └── navigation.ts      # Route path constants
├── layouts/
│   ├── ShellLayout.tsx     # App shell (titlebar + sidebar + outlet + statusbar)
│   ├── Titlebar.tsx
│   ├── Sidebar.tsx
│   ├── Statusbar.tsx
│   └── RightPanel.tsx      # Context-aware right panel
├── pages/
│   ├── Home.tsx
│   ├── Article.tsx
│   ├── Archive.tsx
│   └── Projects.tsx
├── components/
│   ├── ui/                 # PostCard, ProjectCard, CodeBlock, Tag, Breadcrumb, etc.
│   ├── animation/          # BootScreen, GlowEffect, PageTransition
│   └── skeleton/           # PostCardSkeleton, ArticleSkeleton, ProjectCardSkeleton, etc.
├── hooks/                  # usePosts, useProjects, useClock, useGlow
├── services/
│   └── api.ts              # API layer (returns constant data now, ready for Go backend)
├── types/
│   └── index.ts            # Post, Project, Tag, ArchiveYear, etc.
├── App.tsx                 # Router configuration
└── main.tsx                # Entry point
```

## Routing

```
<ShellLayout (Outlet)>
  /                 → Home
  /article/:slug    → Article
  /archive          → Archive
  /projects         → Projects
```

ShellLayout renders the persistent chrome (titlebar, sidebar, statusbar). RightPanel switches content based on current route:
- Home: profile card, stats, tech stack, activity graph, social links
- Article: table of contents, article info, author, reading progress
- Archive: year list, monthly heatmap, category bars, tag cloud
- Projects: GitHub stats, language breakdown, top repos

## Tailwind Theme

### Colors
```js
colors: {
  surface: { DEFAULT: '#0a0e1a', 2: '#0f1424', 3: '#151b2e' },
  border: '#1e2740',
  text: { DEFAULT: '#c8d3e8', dim: '#5a6785' },
  cyan: '#00d4ff', purple: '#b967ff', green: '#05ffa1',
  yellow: '#ffcb6b', pink: '#ff6b9d', orange: '#ff9f43', red: '#ff5370',
}
```

### Responsive Breakpoints
```js
screens: {
  '2xl': { 'max': '1400px' },  // right panel narrow
  'xl':  { 'max': '1100px' },  // hide right panel
  'lg':  { 'max': '900px' },   // sidebar togglable via floating menu
  'md':  { 'max': '720px' },   // single column, sidebar/right panel in overlay
  'sm':  { 'max': '480px' },   // minimum padding
}
```

| Breakpoint | Sidebar | Right Panel | Behavior |
|------------|---------|-------------|----------|
| >1100px | Fixed 240px | Fixed 300px | Standard three-column |
| 900-1100px | Fixed 200px | Hidden | Two-column |
| 720-900px | Floating menu toggle | Floating menu toggle | Togglable overlay |
| <720px | Floating menu toggle | Floating menu toggle | Togglable overlay |

Titlebar control buttons + hamburger icon for mobile overlay panels (slide-in from left/right).

## Animation System (Framer Motion)

1. **Boot Screen** — Terminal line-by-line printer + progress bar, auto-dismiss via AnimatePresence
2. **Page Transition** — AnimatePresence wrapping Outlet, fade + slide between routes; staggered children entry per page
3. **Interactions** — Mouse glow (useMotionValue), card hover effects (scale/translate), reading progress bar
4. **Skeleton Screens** — PostCardSkeleton, ArticleSkeleton, ProjectCardSkeleton using Tailwind animate-pulse; bound to TanStack Query isLoading/isFetching; isomorphic layout to prevent CLS

## Data & Constants Layer

### `config/constants.ts`
All user-facing text centralized as a single `SITE` const object:
- Site metadata
- Author profile
- Stats numbers
- Social links
- Tech stack proficiency
- Navigation tree items
- Navigation path constants

Prototype uses placeholder identity ("Nexus Chen" / "Moribund"). All content easily swappable for real data.

### `services/api.ts`
Functions matching future Go backend endpoints:
- `fetchPosts(): Post[]` — returns constant data with artificial delay
- `fetchPost(slug): Post | null`
- `fetchProjects(): Project[]`
- `fetchArchive(): ArchiveYear[]`

Replace internals with `fetch()` calls when Go backend is ready; hook consumers unchanged.

### Types (`types/index.ts`)
```ts
Post { id, slug, num, title, excerpt, date, readTime, tags, content?, published }
Project { id, name, description, stars, forks, language, tags, icon, url }
Tag { label, color }
ArchiveYear { year, months: ArchiveMonth[] }
ArchiveMonth { month, entries: ArchiveEntry[] }
```

## Component Specifications

### Pages

**Home** — Hero section (gradient title, code-block bio, typing cursor), tab navigation (latest/popular/tagged/series), featured post, post cards list, right panel (profile, stats, tech stack, activity graph, social, currently section)

**Article** — Breadcrumb, article header (metadata, gradient title, tags), article body (headings, code blocks with syntax highlighting, tables, callouts, blockquotes, images), prev/next nav, author card, related posts grid, comments placeholder, right panel (TOC, article info, author mini, reading progress)

**Archive** — Hero with stats, year sections (collapsible with toggle), month groupings, entry cards (date, dot, title, tags, read time), right panel (by year list, monthly heatmap, category bars, tag cloud, social)

**Projects** — Hero, stats bar, featured project card, filter buttons (All/Go/TypeScript/Rust/Python/DevOps), project grid (2-col), right panel (GitHub stats, language bar + breakdown, top repos, social)

### Shared Layouts

**ShellLayout** — CSS grid: titlebar | main-area | statusbar; main-area uses grid for sidebar | content outlet | right panel; responsive breakpoint toggles visibility

**Titlebar** — Window dots (traffic light), path display (green user @ purple host : cyan path), meta info (version, encoding)

**Sidebar** — Search bar, explorer tree (src/ with sub-items, active state), categories with colored dots and counts, archive year links, links section

**Statusbar** — Left (mode label, git branch, sync status, errors/warnings), right (encoding, line ending, file type, clock, battery)

## Implementation Order

1. Install dependencies (tailwindcss, react-router-dom, @tanstack/react-query, framer-motion)
2. Configure Tailwind theme
3. Set up routing in App.tsx
4. Build config/constants.ts and types
5. Build ShellLayout (titlebar, sidebar, statusbar, right panel)
6. Build Home page
7. Build Article page
8. Build Archive page
9. Build Projects page
10. Add animation system (boot screen, page transitions, glow)
11. Add skeleton screens
12. Verify responsive behavior at all breakpoints

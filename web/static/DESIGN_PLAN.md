# Atlas Server Frontend — Design Plan

## Subject & Audience
**Product**: Atlas Server — Self-hosted media server aggregating Turkish streaming providers, live TV, local media, and radio into WebDAV, Stremio, Xtream, and M3U endpoints.

**Primary Users**: 
- Turkish-speaking power users running self-hosted media servers (NAS, mini PCs, home servers)
- Stremio addon users on TV/Android TV
- VLC/Kodi users consuming M3U playlists
- Xtream Codes clients on set-top boxes

**Primary Jobs**:
1. Discover & browse movies/series/anime from 30+ providers
2. Manage live TV channels (500+ Turkish channels with EPG)
3. Configure providers, library, watchlist
4. Generate/share playlist URLs for external players
5. Monitor stream health & server status

---

## Design Principles (Opinionated)

### 1. **"Dark Control Room" Aesthetic**
Not "dark mode" — a deliberate control-room metaphor. Deep navy (#0A101D) with warm amber/gold accents (#F59879, #F8B477). Feels like mission control for media, not a generic SaaS dashboard.

### 2. **Typography as UI**
Single typeface family: **Inter** (variable font). No mixed serif/sans. Weight & scale carry hierarchy. Display uses Inter Tight / Display variant for headlines.

### 3. **Spatial Rhythm over Cards**
Avoid the "card grid everywhere" default. Use **asymmetric content blocks** — hero, rail, grid, list — each with distinct density. Grid only where it serves browsing.

### 4. **One Memorable Motion**
Page load: rail items stagger in, hero content lifts. That's it. No hover-lift on every card. No scroll-reveal spam. Respect `prefers-reduced-motion`.

### 5. **Density Toggle**
Power users want density. Default: comfortable. Compact mode: tighter grids, smaller posters, more rows visible. Persisted in localStorage.

---

## Color Tokens (4 Base + Semantic)

| Token | Hex | Role |
|-------|-----|------|
| `--bg-deep` | `#060910` | Deepest background (rail, modals) |
| `--bg-base` | `#0A101D` | Main background |
| `--bg-elevated` | `#10192B` | Cards, panels, surfaces |
| `--bg-hover` | `#1A263B` | Hover states, active rail items |
| `--fg-primary` | `#F8FAFC` | Primary text |
| `--fg-muted` | `#9FB0C4` | Secondary text, placeholders |
| `--fg-subtle` | `#6B7F9A` | Timestamps, counts |
| `--accent-warm` | `#F59879` | **Primary brand** — CTAs, active states, focus rings |
| `--accent-warm-soft` | `#4A251B` | Accent containers, badges |
| `--accent-gold` | `#F8B477` | Ratings, highlights, warning |
| `--accent-sky` | `#7DD3FC` | Info, live indicators, secondary actions |
| `--accent-success` | `#34D399` | Success, online, enabled |
| `--accent-error` | `#EF6B6B` | Errors, offline, destructive |
| `--border-subtle` | `#2B3B55` | Dividers, card borders |
| `--border-focus` | `#F59879` | Focus rings (3px) |

**Category Badges** (semantic, not decorative):
- Movie: `--badge-movie` `#1D4B7A` / `#DBEAFE`
- Series: `--badge-series` `#4E2B61` / `#F3E8FF`
- Anime: `--badge-anime` `#6E2C27` / `#FFE1D6`
- Live: `--badge-live` `#0A3D2E` / `#A7F3D0`
- Radio: `--badge-radio` `#5C191B` / `#FFDAD6`

---

## Type Scale (Inter Variable)

| Role | Size/Line/Weight | Use |
|------|------------------|-----|
| `--display-xl` | 48px / 1.1 / 800 | Page hero (rare) |
| `--display-lg` | 36px / 1.15 / 700 | Section heroes |
| `--display-md` | 28px / 1.2 / 700 | Card titles (large) |
| `--headline` | 22px / 1.3 / 700 | Section headers |
| `--title-lg` | 18px / 1.35 / 600 | Card titles, list items |
| `--title-md` | 16px / 1.4 / 600 | Button labels, form labels |
| `--body-lg` | 16px / 1.6 / 400 | Body text |
| `--body-md` | 14px / 1.55 / 400 | UI labels, meta |
| `--body-sm` | 13px / 1.5 / 400 | Timestamps, chips |
| `--caption` | 11px / 1.4 / 500 | Badges, pill labels |
| `--mono` | 13px / 1.6 / 400 | URLs, IDs, codes |

**Line length cap**: 72ch for body, 55ch for cards.

---

## Layout Concept

### Desktop (≥1024px) — Three-Zone Layout

```
┌─────────────────────────────────────────────────────────────┐
│  ║  RAIL (88px)  │          MAIN CONTENT (flex-1)          │
│  ║  ────────────  ├────────────────────────────────────────┤
│  ║  Logo          │  TOP BAR (64px)                        │
│  ║  Nav Items     │  [Search]          [User] [Settings]   │
│  ║  (7 items)     ├────────────────────────────────────────┤
│  ║                │  CONTENT AREA                            │
│  ║  Bottom:       │  ┌──────────────────────────────────┐  │
│  ║  Version       │  │ HERO / FEATURED                  │  │
│  ║  Status dot    │  │ (asymmetric: poster + meta)      │  │
│  ║                │  ├──────────────────────────────────┤  │
│  ║                │  │ CONTENT BLOCKS (vertical stack)  │  │
│  ║                │  │ • Trending Movies (grid)         │  │
│  ║                │  │ • Live TV Now (horizontal scroll)│  │
│  ║                │  │ • Continue Watching (rail)       │  │
│  ║                │  │ • Providers (list with status)   │  │
│  ║                │  └──────────────────────────────────┘  │
└─────────────────────────────────────────────────────────────┘
```

### Tablet (640–1023px) — Collapsed Rail

- Rail becomes bottom nav bar (5 items max)
- Content stacks single-column
- Grids: 2-col → 1-col

### Mobile (<640px) — Bottom Nav + Drawer

- Bottom nav: Home, Live, Library, Search, More
- Side drawer for provider management, settings
- Posters: 16:9 aspect, full-width rows

---

## Component Inventory

### Navigation
- **NavRail** (desktop): Icon + tooltip, active indicator pill
- **BottomNav** (mobile/tablet): 5 slots, center FAB for search
- **Drawer** (mobile): Providers, Settings, Profile

### Content Blocks
- **HeroBlock**: Asymmetric — poster left (40%), meta/CTA right
- **MediaGrid**: Masonry-aware grid, density toggle
- **HorizontalRail**: Touch-scroll, snap, genre/group chips above
- **ProviderList**: Table-like rows with status dots, actions
- **LiveChannelGrid**: Compact cards with now/next EPG

### Forms & Controls
- **SearchBar**: Floating, expands on focus, shortcut hint (⌘K)
- **FilterChips**: Single-select row, scrollable
- **ToggleSwitch**: For density, compact mode, provider enable
- **Toast**: Top-right, auto-dismiss, actionable

### Feedback
- **Skeleton**: Shimmer matching card shapes
- **EmptyState**: Illustration + action button
- **ErrorBanner**: Inline, dismissible, retry action

---

## Interaction Principles

| Interaction | Behavior |
|-------------|----------|
| Search | ⌘K opens, debounced 250ms, shows recent + providers |
| Poster hover | Scale 1.02 (subtle), reveal play overlay |
| Rail item | No lift — color shift + indicator |
| Density toggle | Instant reflow, persists |
| Provider toggle | Optimistic UI, rollback on error |
| Play action | Opens modal with source picker (Stremio-style) |

---

## Accessibility Baseline

- Focus visible: 3px `--accent-warm` outline, offset 2px
- Color contrast: All text ≥ 4.5:1, UI ≥ 3:1
- `prefers-reduced-motion`: Disable stagger, scale, shimmer
- ARIA: Live regions for toasts, search results count
- Keyboard: All interactive elements reachable, logical order

---

## File Structure (Proposed)

```
web/static/
├── index.html           # Shell — loads CSS/JS, mounts app
├── css/
│   ├── tokens.css       # CSS custom properties (colors, type, spacing)
│   ├── reset.css        # Minimal normalize
│   ├── layout.css       # Rail, main, responsive breakpoints
│   ├── components.css   # Buttons, chips, cards, grids, forms
│   ├── states.css       # Focus, hover, disabled, loading, empty
│   └── motion.css       # Keyframes, transitions, reduced-motion
├── js/
│   ├── app.js           # Bootstrap, router, state
│   ├── api.js           # Fetch wrappers, error handling
│   ├── store.js         # Reactive state (density, user, providers)
│   ├── router.js        # Hash-based SPA routing
│   └── components/
│       ├── NavRail.js
│       ├── SearchBar.js
│       ├── MediaGrid.js
│       ├── HorizontalRail.js
│       ├── ProviderList.js
│       ├── HeroBlock.js
│       ├── Toast.js
│       └── Modal.js
└── icons/
    └── inline.svg       # Symbol sprite for all icons
```

---

## Build Strategy

**No build step**. ES modules loaded directly in browser. Import map in index.html for bare specifiers. Dev server serves static/ with correct MIME types.

Production: Go embeds `static/` at compile time via `//go:embed static/...` — single binary, zero runtime deps.

---

## Migration from Current

| Current | New |
|---------|-----|
| Single 11k-line HTML const | Modular files |
| Material 3 tokens only | Atlas-branded tokens + M3 shape/motion |
| All-in-one handler.go | Separated: Go serves static, API only |
| Inline event handlers | Delegated event listeners |
| No routing | Hash-based SPA (`#/movies`, `#/live`, `#/settings`) |
| Density: fixed | Density: user-controlled |

---

## Open Questions

1. **Auth**: Current has multi-user mode. New UI needs login screen + session handling.
2. **Real-time**: Live health checks — WebSocket or polling?
3. **Offline**: Service worker for cached posters/EPG?
4. **i18n**: Currently TR hardcoded. Design supports EN/TR toggle.

---

## Next Steps

1. ✅ Create DESIGN_PLAN.md
2. Create token CSS + base HTML shell
3. Build core components (NavRail, SearchBar, MediaGrid)
4. Wire API layer to existing `/api/*` endpoints
5. Add routing + page compositions
6. Polish: density toggle, toasts, skeletons, empty states
7. Replace embedded HTML in handler.go with static file serving
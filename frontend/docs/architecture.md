# Frontend architecture

Mobile-first React 19 + Vite app (React Router, SWR, Tailwind v4) talking to the Go API.

## Component tree

```mermaid
flowchart TD
  main[main.tsx] --> App
  App --> AppProvider["AppProvider<br/>SWRConfig: one fetcher, SWR keys = API paths"]
  AppProvider --> Router["RouterProvider<br/>root ErrorBoundary, lazy route chunks"]
  Router --> Public["landing, login, register<br/>(AuthLayout)"]
  Router --> Shell[SignedInShell]
  Router --> NotFound[not-found]
  Shell --> Realtime["RealtimeProvider<br/>one EventSource on /api/v1/events"]
  Realtime --> AppShell["AppShell<br/>nav: home / chat / history"]
  AppShell --> Pages["app/routes/* pages<br/>home, chat, history, dogs, book, bookings, walker, profile"]
  Pages --> Features["features/&lt;domain&gt;/components<br/>+ api.ts hooks (useSWR / useSWRMutation)"]
  Features --> Shared["components/ui, lib/api-client"]
```

Data flow: feature hooks read and write through SWR keyed by API path; `lib/api-client`
unwraps `{data}` and throws `ApiError`. Realtime events (`useRealtimeEvent`) only patch or
revalidate SWR caches, and a reconnect revalidates everything.

## Folder structure

```
dogwalk/frontend/
├── vite.config.ts      "@/" alias; dev proxy /api + /uploads → localhost:8080
├── eslint.config.js    lint config + import-boundary rules (see Rules)
├── .env.example        VITE_API_URL (empty in dev)
├── public/sw.js        Web Push service worker (plain JS, outside the build)
└── src/
    ├── main.tsx
    ├── index.css       Tailwind entry, fonts, design tokens (@theme)
    ├── app/            wiring + pages; may import anything
    │   ├── app.tsx, provider.tsx (SWRConfig), router.tsx (lazy routes, root ErrorBoundary)
    │   ├── shell.tsx              SignedInShell: AppShell + nav badges, inside RealtimeProvider
    │   ├── realtime-provider.tsx  the one EventSource on GET /api/v1/events
    │   └── routes/                thin pages that compose features (one file per route)
    ├── features/       one folder per backend domain: api.ts (SWR hooks) + components/,
    │                   plus schema.ts / status.ts / hooks/ when needed
    ├── components/     shared UI: ui/ (design-system primitives), layouts/ (AppShell,
    │                   AuthLayout), and pieces used by 2+ features
    ├── lib/            api-client (fetch wrapper, ApiError), realtime, push, form-errors, geocode, image
    ├── hooks/          generic hooks only
    ├── config/         app constants, env, paths (route path builders)
    ├── constants/      shared enum values + labels (dog traits)
    ├── types/api.ts    entity types mirroring the API contract
    └── utils/          formatting, route params, geo
```

## Import rules

| Folder | May import |
|---|---|
| `app/` | everything |
| `features/<domain>/` | shared folders + its own files (relative paths); never another feature |
| `components/`, `hooks/`, `lib/`, `config/`, `constants/`, `types/`, `utils/` | shared folders only |

When a page needs two features, the route in `app/routes/` composes them. Code moves to a
shared folder on its second user. No barrel `index.ts` files. Enforced by
`eslint.config.js`.

## State

- Server data: SWR only, no global store.
- Booking wizard progress: URL search params (survives refresh and the Stripe round trip).
- Everything else: local `useState`.

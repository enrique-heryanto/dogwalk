# Dogwalk frontend

React 19 + Vite + React Router + SWR + Tailwind. Architecture: [docs/architecture.md](docs/architecture.md).

## Run (dev)

Requirements: Node 24 (what the Docker build uses), and the backend running on `:8080`
(see `dogwalk/backend/README.md`).

```bash
cp .env.example .env   # leave VITE_API_URL empty in dev
npm install
npm run dev            # http://localhost:5173, proxies /api and /uploads to localhost:8080
```

The backend's `FRONTEND_URL` / `CORS_ORIGINS` already default to `http://localhost:5173`.
Set `VITE_API_URL` only when serving the frontend from a different origin than the API
(then the backend's `CORS_ORIGINS` must include this origin).

## Run with Docker

From `dogwalk/`: `docker compose up --build`, then open http://localhost. The gateway
serves this app and forwards `/api` and `/uploads` to the backend. `.env` is baked in at
build time, so rebuild after changing it.

## Scripts

| Script | Does |
|---|---|
| `npm run dev` | Dev server with HMR |
| `npm run build` | Type-check (`tsc -b`) + production build to `dist/` |
| `npm run lint` | ESLint, including the import-boundary rules |
| `npm run preview` | Serve the production build |

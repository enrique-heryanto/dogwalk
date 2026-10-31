# Dogwalk frontend

React 19 + Vite + React Router + SWR + Tailwind. Folder structure and conventions:
[`documentation/frontend-architecture.md`](../../documentation/frontend-architecture.md).

## Run

```bash
npm install
npm run dev      # http://localhost:5173 — proxies /api and /uploads to the backend on :8080
```

Start the backend first (`dogwalk/backend`). Its `FRONTEND_URL` / `CORS_ORIGINS`
already default to `http://localhost:5173`.

## Scripts

| Script | Does |
|---|---|
| `npm run dev` | Dev server with HMR |
| `npm run build` | Type-check (`tsc -b`) + production build to `dist/` |
| `npm run lint` | ESLint, including the import-boundary rules |
| `npm run preview` | Serve the production build |

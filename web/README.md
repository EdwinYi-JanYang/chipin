# ChipIn web

Server-rendered React Router 7 app for ChipIn. It talks to the Go API through a
small BFF proxy and, once the API publishes its OpenAPI document, through
generated TanStack Query hooks.

## Stack

- React Router 7 + React 19 (SSR)
- TanStack Query
- Orval (generated API client)
- Base UI + shadcn-style components
- Tailwind CSS v4
- Biome and Vitest

## Getting started

From the repository root:

```bash
pnpm install
cp web/.env.example web/.env
pnpm --filter web dev
```

The dev server proxies `/v1`, `/mcp`, the OAuth and agent registration routes,
and the OpenAPI document to `API_ORIGIN` (default `http://localhost:8080`).

Set `LOCAL_AUTH_BYPASS=true` in both `api/.env` and `web/.env` to sign in as
the local development person without Google credentials.

## Commands

```bash
pnpm --filter web dev        # dev server
pnpm --filter web lint       # typecheck plus Biome
pnpm --filter web test       # Vitest
pnpm --filter web build      # production build
pnpm --filter web api:generate
```

`api:generate` reads `../api/openapi/openapi.json` and writes `app/generated/api`.
The settings screens currently use hand-written fetch functions in
`app/features/settings/api.ts` until the generated client replaces them.

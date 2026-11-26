# syntax=docker/dockerfile:1.7

FROM node:22-alpine AS base
WORKDIR /app
ENV PNPM_HOME="/pnpm"
ENV PATH="$PNPM_HOME:$PATH"
RUN corepack enable

FROM base AS deps
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY web/package.json web/package.json
RUN --mount=type=cache,id=pnpm-store,target=/pnpm/store pnpm install --store-dir /pnpm/store --frozen-lockfile

FROM base AS build
COPY --from=deps /app /app
COPY web web
RUN pnpm --filter web build

FROM base AS runner
ENV NODE_ENV=production
COPY package.json pnpm-lock.yaml pnpm-workspace.yaml ./
COPY web/package.json web/package.json
RUN --mount=type=cache,id=pnpm-store,target=/pnpm/store pnpm install --store-dir /pnpm/store --frozen-lockfile --prod --filter web...
COPY --from=build /app/web/build web/build
COPY --from=build /app/web/public web/public
CMD ["pnpm", "--filter", "web", "start"]

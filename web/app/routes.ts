import { index, type RouteConfig, route } from "@react-router/dev/routes"

const proxyRoute = (path: string, file: string) => route(path, file)

const devRoutes: RouteConfig =
  process.env.NODE_ENV === "production"
    ? []
    : [route("dev/shell", "routes/dev.shell.tsx")]

export default [
  index("routes/home.tsx"),
  route("app", "routes/app-layout.tsx", [
    index("routes/app.index.tsx"),
    route("settings", "routes/app.settings.tsx"),
  ]),
  ...devRoutes,
  route("auth/google/start", "routes/auth.google.start.ts"),
  route("auth/callback", "routes/auth.callback.ts"),
  route("auth/logout", "routes/auth.logout.ts"),
  route("claim", "routes/claim.tsx"),
  proxyRoute("auth.md", "routes/auth-md.proxy.ts"),
  proxyRoute(".well-known/*", "routes/well-known.proxy.ts"),
  proxyRoute("agent/*", "routes/agent.proxy.ts"),
  proxyRoute("oauth2/*", "routes/oauth2.proxy.ts"),
  proxyRoute("v1/*", "routes/api.proxy.ts"),
  proxyRoute("docs", "routes/docs.proxy.ts"),
  proxyRoute("openapi", "routes/openapi.proxy.ts"),
  proxyRoute("openapi.json", "routes/openapi-json.proxy.ts"),
  proxyRoute("openapi.yaml", "routes/openapi-yaml.proxy.ts"),
  proxyRoute("schemas/*", "routes/schemas.proxy.ts"),
  proxyRoute("mcp", "routes/mcp.proxy.ts"),
  proxyRoute("mcp/*", "routes/mcp-splat.proxy.ts"),
] satisfies RouteConfig

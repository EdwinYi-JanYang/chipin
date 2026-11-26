export type McpClientId = "claude-code" | "claude-desktop" | "cursor"

export type McpClientDefinition = {
  configPath: string
  id: McpClientId
  label: string
  language: "bash" | "json"
  snippet: (origin: string) => string
}

export const mcpUrl = (origin: string) => `${origin.replace(/\/+$/, "")}/mcp`

const bearer = "cik_your_api_key"

export const MCP_CLIENTS: readonly McpClientDefinition[] = [
  {
    configPath: "Run in your terminal",
    id: "claude-code",
    label: "Claude Code",
    language: "bash",
    snippet: (origin) =>
      [
        `claude mcp add --transport http chipin ${mcpUrl(origin)} \\`,
        `  --header "Authorization: Bearer ${bearer}"`,
      ].join("\n"),
  },
  {
    configPath:
      "~/Library/Application Support/Claude/claude_desktop_config.json",
    id: "claude-desktop",
    label: "Claude Desktop",
    language: "json",
    snippet: (origin) =>
      JSON.stringify(
        {
          mcpServers: {
            chipin: {
              headers: { Authorization: `Bearer ${bearer}` },
              type: "http",
              url: mcpUrl(origin),
            },
          },
        },
        null,
        2
      ),
  },
  {
    configPath: "~/.cursor/mcp.json",
    id: "cursor",
    label: "Cursor",
    language: "json",
    snippet: (origin) =>
      JSON.stringify(
        {
          mcpServers: {
            chipin: {
              headers: { Authorization: `Bearer ${bearer}` },
              url: mcpUrl(origin),
            },
          },
        },
        null,
        2
      ),
  },
]

export const mcpClient = (id: McpClientId) =>
  MCP_CLIENTS.find((client) => client.id === id) ?? MCP_CLIENTS[0]

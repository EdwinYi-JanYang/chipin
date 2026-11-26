// Only same-origin, path-like return targets are honoured: anything else could
// bounce a freshly signed-in person off-site.
export const safeReturnToPath = (value: unknown): string | null => {
  if (typeof value !== "string") {
    return null
  }

  const trimmed = value.trim()
  if (!trimmed.startsWith("/") || trimmed.startsWith("//")) {
    return null
  }

  if (
    trimmed.includes("\\") ||
    trimmed.includes("\n") ||
    trimmed.includes("\r")
  ) {
    return null
  }

  return trimmed
}

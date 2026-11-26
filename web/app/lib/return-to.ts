// Browsers drop control characters and treat a backslash as a slash, so
// "/\t/attacker.example" would become "//attacker.example".
const hasUnsafeCharacter = (value: string) =>
  [...value].some((character) => {
    const code = character.codePointAt(0) ?? 0
    return code < 0x20 || code === 0x7f || character === "\\"
  })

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

  if (hasUnsafeCharacter(trimmed)) {
    return null
  }

  return trimmed
}

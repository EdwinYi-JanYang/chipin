import type { KeyboardEvent } from "react"

export function stopHotkeyPropagation(event: KeyboardEvent) {
  if (
    event.key.length === 1 &&
    !event.metaKey &&
    !event.ctrlKey &&
    !event.altKey
  ) {
    event.stopPropagation()
  }
}

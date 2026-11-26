import { useEffect, useRef } from "react"

export type HotkeyHandler = (event: KeyboardEvent) => void
export type HotkeyMap = Readonly<Record<string, HotkeyHandler>>

export const isTypingTarget = (target: EventTarget | null) => {
  if (!(target instanceof HTMLElement)) {
    return false
  }

  if (target.isContentEditable) {
    return true
  }

  return ["INPUT", "TEXTAREA", "SELECT"].includes(target.tagName)
}

export function useHotkeys(hotkeys: HotkeyMap, enabled = true) {
  const bindings = useRef(hotkeys)
  bindings.current = hotkeys

  useEffect(() => {
    if (!enabled) {
      return
    }

    const onKeyDown = (event: KeyboardEvent) => {
      if (
        event.defaultPrevented ||
        event.metaKey ||
        event.ctrlKey ||
        event.altKey
      ) {
        return
      }

      if (isTypingTarget(event.target)) {
        return
      }

      const key = event.key.length === 1 ? event.key.toLowerCase() : event.key
      const handler = bindings.current[key]
      if (!handler) {
        return
      }

      event.preventDefault()
      handler(event)
    }

    window.addEventListener("keydown", onKeyDown)
    return () => window.removeEventListener("keydown", onKeyDown)
  }, [enabled])
}

import { useRef } from "react"
import { useNavigate } from "react-router"

import { useHotkeys } from "~/hooks/use-hotkeys"

export type GotoTarget = "dashboard" | "activity" | "expenses"

export const GOTO_ROUTES: Record<GotoTarget, string> = {
  activity: "/app/activity",
  dashboard: "/app",
  expenses: "/app/expenses",
}

export const GOTO_TIMEOUT_MS = 1200

export type GotoState = {
  pendingSince: number | null
}

export const initialGotoState: GotoState = { pendingSince: null }

const gotoTargetFor = (key: string): GotoTarget | null => {
  if (key === "d") {
    return "dashboard"
  }
  if (key === "a") {
    return "activity"
  }
  if (key === "e") {
    return "expenses"
  }
  return null
}

export const reduceGotoKey = (
  state: GotoState,
  key: string,
  now: number
): { state: GotoState; target: GotoTarget | null } => {
  if (key === "g") {
    return { state: { pendingSince: now }, target: null }
  }

  if (
    state.pendingSince !== null &&
    now - state.pendingSince <= GOTO_TIMEOUT_MS
  ) {
    return { state: initialGotoState, target: gotoTargetFor(key) }
  }

  return { state: initialGotoState, target: null }
}

export const useGotoHotkeys = (onSettleUp: () => void) => {
  const navigate = useNavigate()
  const state = useRef<GotoState>(initialGotoState)

  useHotkeys({
    a: () => {
      const next = reduceGotoKey(state.current, "a", Date.now())
      state.current = next.state
      if (next.target) {
        void navigate(GOTO_ROUTES[next.target])
      }
    },
    d: () => {
      const next = reduceGotoKey(state.current, "d", Date.now())
      state.current = next.state
      if (next.target) {
        void navigate(GOTO_ROUTES[next.target])
      }
    },
    e: () => {
      const next = reduceGotoKey(state.current, "e", Date.now())
      state.current = next.state
      if (next.target) {
        void navigate(GOTO_ROUTES[next.target])
      }
    },
    g: () => {
      state.current = reduceGotoKey(state.current, "g", Date.now()).state
    },
    s: onSettleUp,
  })
}

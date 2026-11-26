import { useOutletContext } from "react-router"

import { Dashboard } from "~/features/dashboard/dashboard-view"

import type { AppShellContext } from "./app-layout"

export default function AppIndexRoute() {
  const { shell } = useOutletContext<AppShellContext>()

  return <Dashboard shell={shell} />
}

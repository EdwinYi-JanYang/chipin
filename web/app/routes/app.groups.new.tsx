import { useOutletContext } from "react-router"

import { GroupsIndex } from "~/features/groups/groups-index"

import type { AppShellContext } from "./app-layout"

export default function AppNewGroupRoute() {
  const { shell } = useOutletContext<AppShellContext>()

  return <GroupsIndex createOnLoad me={shell.me} />
}

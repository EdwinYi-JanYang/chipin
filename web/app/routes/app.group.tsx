import { useOutletContext, useParams } from "react-router"

import { GroupDetail } from "~/features/groups/group-detail"

import type { AppShellContext } from "./app-layout"

export default function AppGroupRoute() {
  const { groupId } = useParams()
  const { shell } = useOutletContext<AppShellContext>()

  if (!groupId) {
    return null
  }

  return <GroupDetail groupId={groupId} key={groupId} me={shell.me} />
}

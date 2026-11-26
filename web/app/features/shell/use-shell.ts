import {
  useGetV1ActivityUnreadCount,
  useGetV1Balances,
  useGetV1Friends,
  useGetV1Groups,
} from "~/generated/api/client"

import { successData } from "~/lib/api-response"
import type { ShellSnapshot } from "./loader.server"
import { buildShellData, type ShellData, type ShellMe } from "./shell-data"

export const useShellData = (
  me: ShellMe,
  snapshot: ShellSnapshot
): ShellData => {
  const groupsQuery = useGetV1Groups(undefined, {
    query: {
      initialData: {
        data: { groups: snapshot.groups ?? [] },
        headers: new Headers(),
        status: 200,
      },
      initialDataUpdatedAt: snapshot.fetchedAt,
    },
  })
  const friendsQuery = useGetV1Friends({
    query: {
      initialData: {
        data: { friends: snapshot.friends ?? [] },
        headers: new Headers(),
        status: 200,
      },
      initialDataUpdatedAt: snapshot.fetchedAt,
    },
  })
  const balancesQuery = useGetV1Balances(
    snapshot.balances
      ? {
          query: {
            initialData: {
              data: snapshot.balances,
              headers: new Headers(),
              status: 200,
            },
            initialDataUpdatedAt: snapshot.fetchedAt,
          },
        }
      : undefined
  )
  const unreadQuery = useGetV1ActivityUnreadCount({
    query: {
      initialData: {
        data: { count: snapshot.unreadCount ?? 0 },
        headers: new Headers(),
        status: 200,
      },
      initialDataUpdatedAt: snapshot.fetchedAt,
      refetchInterval: 60_000,
      refetchOnWindowFocus: true,
    },
  })

  return buildShellData({
    balances: successData(balancesQuery.data?.data),
    friends: successData(friendsQuery.data?.data)?.friends ?? [],
    groups: successData(groupsQuery.data?.data)?.groups ?? [],
    me,
    unreadCount: successData(unreadQuery.data?.data)?.count ?? 0,
  })
}

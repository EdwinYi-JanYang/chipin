import type {
  BalancesResponseBody,
  GroupBody,
  ListFriendsResponseBody,
  ListGroupsResponseBody,
  Person,
  UnreadCountResponseBody,
} from "~/generated/api/model"
import { fetchApi } from "~/lib/api.server"

export type ShellSnapshot = {
  balances: BalancesResponseBody | null
  fetchedAt: number
  friends: Person[] | null
  groups: GroupBody[] | null
  unreadCount: number | null
}

const getJson = async <T>(
  request: Request,
  pathname: string
): Promise<T | null> => {
  try {
    const { response } = await fetchApi(request, {
      headers: { Accept: "application/json" },
      method: "GET",
      pathname,
    })
    if (!response.ok) {
      return null
    }

    return (await response.json()) as T
  } catch {
    return null
  }
}

export const loadShellSnapshot = async (
  request: Request
): Promise<ShellSnapshot> => {
  const [groups, balances, friends, unread] = await Promise.all([
    getJson<ListGroupsResponseBody>(request, "/v1/groups"),
    getJson<BalancesResponseBody>(request, "/v1/balances"),
    getJson<ListFriendsResponseBody>(request, "/v1/friends"),
    getJson<UnreadCountResponseBody>(request, "/v1/activity/unread-count"),
  ])

  const complete =
    groups !== null && balances !== null && friends !== null && unread !== null

  return {
    balances,
    fetchedAt: complete ? Date.now() : 0,
    friends: friends?.friends ?? null,
    groups: groups?.groups ?? null,
    unreadCount: unread?.count ?? null,
  }
}

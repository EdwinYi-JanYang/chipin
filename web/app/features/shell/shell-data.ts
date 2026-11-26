import type {
  FriendBalanceBody,
  GroupBalanceBody,
  GroupBody,
  MoneyBody,
  Person,
} from "~/generated/api/model"

export type ShellMe = {
  id: string
  name: string
  email: string | null
  defaultCurrency: string
}

export type ShellBalance = {
  amountMinor: number
  currency: string
}

export type BalanceTone = "owed" | "owe" | "settled"

export type ShellGroupKind = "home" | "trip" | "couple" | "other"

export type ShellPerson = {
  id: string
  name: string
  avatarUrl: string
  isPlaceholder: boolean
}

export type ShellGroup = {
  id: string
  name: string
  kind: ShellGroupKind
  balance: ShellBalance | null
}

export type ShellFriend = ShellPerson & {
  balance: ShellBalance | null
}

export type ShellData = {
  me: ShellMe
  unreadCount: number
  groups: ShellGroup[]
  friends: ShellFriend[]
}

const GROUP_KINDS: readonly ShellGroupKind[] = [
  "home",
  "trip",
  "couple",
  "other",
]

export const balanceTone = (balance: ShellBalance | null): BalanceTone => {
  if (!balance || balance.amountMinor === 0) {
    return "settled"
  }

  return balance.amountMinor > 0 ? "owed" : "owe"
}

export const shellBalanceCaption = (balance: ShellBalance | null) => {
  const tone = balanceTone(balance)
  if (tone === "settled" || !balance) {
    return "settled up"
  }

  return tone === "owed" ? "you are owed" : "you owe"
}

export const shellGroupKind = (kind: string): ShellGroupKind =>
  GROUP_KINDS.find((known) => known === kind) ?? "other"

export const shellBalance = (
  amounts: readonly MoneyBody[] | null | undefined
): ShellBalance | null => {
  for (const amount of amounts ?? []) {
    if (amount.amount_minor !== 0) {
      return { amountMinor: amount.amount_minor, currency: amount.currency }
    }
  }

  return null
}

const balancesByGroup = (balances: readonly GroupBalanceBody[]) =>
  new Map(balances.map((line) => [line.group_id, line.balances]))

const balancesByFriend = (balances: readonly FriendBalanceBody[]) =>
  new Map(balances.map((line) => [line.person.id, line.balances]))

export const toShellGroups = (
  groups: readonly GroupBody[],
  balances: readonly GroupBalanceBody[] | null | undefined
): ShellGroup[] => {
  const byGroup = balancesByGroup(balances ?? [])

  return groups.map((group) => ({
    balance: shellBalance(byGroup.get(group.id)),
    id: group.id,
    kind: shellGroupKind(group.kind),
    name: group.name,
  }))
}

export const toShellFriends = (
  friends: readonly Person[],
  balances: readonly FriendBalanceBody[] | null | undefined
): ShellFriend[] => {
  const byFriend = balancesByFriend(balances ?? [])

  return friends.map((friend) => ({
    avatarUrl: friend.avatar_url,
    balance: shellBalance(byFriend.get(friend.id)),
    id: friend.id,
    isPlaceholder: friend.is_placeholder,
    name: friend.name,
  }))
}

export type ShellBalances = {
  friends: readonly FriendBalanceBody[] | null
  groups: readonly GroupBalanceBody[] | null
}

export const buildShellData = ({
  balances,
  friends,
  groups,
  me,
  unreadCount,
}: {
  balances: ShellBalances | null
  friends: readonly Person[]
  groups: readonly GroupBody[]
  me: ShellMe
  unreadCount: number
}): ShellData => ({
  friends: toShellFriends(friends, balances?.friends),
  groups: toShellGroups(groups, balances?.groups),
  me,
  unreadCount,
})

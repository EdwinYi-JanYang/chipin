import type {
  ShellBalance,
  ShellFriend,
  ShellGroup,
} from "~/features/shell/shell-data"

export type DashboardFigures = {
  currency: string
  mixedCurrencies: boolean
  netMinor: number
  owedMinor: number
  oweMinor: number
}

export type SettlementDirection = "owe" | "owed"

export type SettlementSuggestion = {
  amountMinor: number
  currency: string
  direction: SettlementDirection
  friend: ShellFriend
  group: ShellGroup | null
}

export type PeopleByBalance = {
  owesYou: ShellFriend[]
  settled: ShellFriend[]
  youOwe: ShellFriend[]
}

const absoluteBalance = (balance: ShellBalance) => Math.abs(balance.amountMinor)

export const groupForBalance = (
  balance: ShellBalance | null,
  groups: readonly ShellGroup[]
) => {
  if (!balance || balance.amountMinor === 0) {
    return null
  }

  return (
    groups.find(
      (group) =>
        group.balance?.amountMinor === balance.amountMinor &&
        group.balance.currency === balance.currency
    ) ?? null
  )
}

export const dashboardFigures = (
  groups: readonly ShellGroup[],
  currency: string
): DashboardFigures => {
  let owedMinor = 0
  let oweMinor = 0
  let mixedCurrencies = false

  for (const group of groups) {
    if (!group.balance || group.balance.amountMinor === 0) {
      continue
    }

    if (group.balance.currency !== currency) {
      mixedCurrencies = true
      continue
    }

    if (group.balance.amountMinor > 0) {
      owedMinor += group.balance.amountMinor
    } else {
      oweMinor += absoluteBalance(group.balance)
    }
  }

  return {
    currency,
    mixedCurrencies,
    netMinor: owedMinor - oweMinor,
    owedMinor,
    oweMinor,
  }
}

export const settlementSuggestions = (
  friends: readonly ShellFriend[],
  groups: readonly ShellGroup[],
  limit = 5
): SettlementSuggestion[] =>
  friends
    .filter(
      (friend): friend is ShellFriend & { balance: ShellBalance } =>
        friend.balance !== null && friend.balance.amountMinor !== 0
    )
    .map(
      (friend): SettlementSuggestion => ({
        amountMinor: absoluteBalance(friend.balance),
        currency: friend.balance.currency,
        direction: friend.balance.amountMinor < 0 ? "owe" : "owed",
        friend,
        group: groupForBalance(friend.balance, groups),
      })
    )
    .sort((left, right) => {
      if (left.direction !== right.direction) {
        return left.direction === "owe" ? -1 : 1
      }

      return right.amountMinor - left.amountMinor
    })
    .slice(0, limit)

export const peopleByBalance = (
  friends: readonly ShellFriend[]
): PeopleByBalance => ({
  owesYou: friends
    .filter((friend) => (friend.balance?.amountMinor ?? 0) > 0)
    .sort(
      (left, right) =>
        (right.balance?.amountMinor ?? 0) - (left.balance?.amountMinor ?? 0)
    ),
  settled: friends.filter(
    (friend) => !friend.balance || friend.balance.amountMinor === 0
  ),
  youOwe: friends
    .filter((friend) => (friend.balance?.amountMinor ?? 0) < 0)
    .sort(
      (left, right) =>
        (left.balance?.amountMinor ?? 0) - (right.balance?.amountMinor ?? 0)
    ),
})

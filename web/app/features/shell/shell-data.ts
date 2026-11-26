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

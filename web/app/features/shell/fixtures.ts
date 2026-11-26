import type { ShellData, ShellFriend, ShellGroup, ShellMe } from "./shell-data"

export const fixtureShellMe: ShellMe = {
  defaultCurrency: "USD",
  email: "billy@example.com",
  id: "0195df03-b401-7000-8000-000000000001",
  name: "Billy Lee",
}

const groups: ShellGroup[] = [
  {
    balance: { amountMinor: 4210, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000101",
    kind: "trip",
    name: "Lisbon trip",
  },
  {
    balance: { amountMinor: -2385, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000102",
    kind: "home",
    name: "Maple Street",
  },
  {
    balance: { amountMinor: 0, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000103",
    kind: "couple",
    name: "Sunday suppers",
  },
  {
    balance: { amountMinor: -1299, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000104",
    kind: "other",
    name: "Cabin weekend",
  },
]

const friends: ShellFriend[] = [
  {
    avatarUrl: "",
    balance: { amountMinor: 4210, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000201",
    isPlaceholder: false,
    name: "Sam Rivera",
  },
  {
    avatarUrl: "",
    balance: { amountMinor: -2385, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000202",
    isPlaceholder: false,
    name: "Alex Chen",
  },
  {
    avatarUrl: "",
    balance: { amountMinor: 0, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000203",
    isPlaceholder: false,
    name: "Priya Nair",
  },
  {
    avatarUrl: "",
    balance: { amountMinor: 0, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000204",
    isPlaceholder: true,
    name: "Grandma",
  },
  {
    avatarUrl: "",
    balance: { amountMinor: -1299, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000205",
    isPlaceholder: false,
    name: "Jordan Blake",
  },
  {
    avatarUrl: "",
    balance: { amountMinor: 0, currency: "USD" },
    id: "0195df03-b401-7000-8000-000000000206",
    isPlaceholder: false,
    name: "Mia Okafor",
  },
]

const inCurrency = (
  balance: ShellGroup["balance"],
  currency: string
): ShellGroup["balance"] => (balance ? { ...balance, currency } : null)

// Temporary: the groups, friends and balances endpoints land with the ledger
// screens. The shell only depends on ShellData, so replacing this function is
// the whole swap.
export const getShellData = async (me: ShellMe): Promise<ShellData> => ({
  friends: friends.map((friend) => ({
    ...friend,
    balance: inCurrency(friend.balance, me.defaultCurrency),
  })),
  groups: groups.map((group) => ({
    ...group,
    balance: inCurrency(group.balance, me.defaultCurrency),
  })),
  me,
  unreadCount: 3,
})

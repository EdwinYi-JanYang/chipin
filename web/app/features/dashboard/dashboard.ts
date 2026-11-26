import type { ShellGroup } from "~/features/shell/shell-data"
import type {
  ConvertedTotalBody,
  CurrencyTotalBody,
  FriendBalanceBody,
  MoneyBody,
  Person,
  SuggestionBody,
} from "~/generated/api/model"

export type BalancesInput = {
  converted: ConvertedTotalBody | null
  totals: CurrencyTotalBody[] | null
}

export type CurrencyFigure = {
  currency: string
  netMinor: number
  owedMinor: number
  oweMinor: number
}

export type DashboardFigures = {
  converted: CurrencyFigure | null
  defaultCurrency: string
  mixedCurrencies: boolean
  ratesDate: string | null
  rows: CurrencyFigure[]
}

export type DashboardPerson = {
  balances: MoneyBody[]
  groupName: string | null
  person: Person
}

export type DashboardPeople = {
  owesYou: DashboardPerson[]
  settled: DashboardPerson[]
  youOwe: DashboardPerson[]
}

export type SuggestionDirection = "owe" | "owed"

export type DashboardSuggestion = {
  amountMinor: number
  currency: string
  direction: SuggestionDirection
  groupId: string | null
  groupName: string | null
  person: Person
}

const toFigure = (total: CurrencyTotalBody): CurrencyFigure => ({
  currency: total.currency,
  netMinor: total.net_minor,
  owedMinor: total.owed_to_me_minor,
  oweMinor: total.i_owe_minor,
})

export const dashboardFigures = (
  balances: BalancesInput | null,
  defaultCurrency: string
): DashboardFigures => {
  const rows = (balances?.totals ?? []).map(toFigure)
  const converted = balances?.converted ? toFigure(balances.converted) : null

  return {
    converted,
    defaultCurrency,
    mixedCurrencies:
      rows.length > 1 ||
      (converted !== null &&
        rows.some((row) => row.currency !== converted.currency)),
    ratesDate: balances?.converted?.rates_date ?? null,
    rows,
  }
}

const nonZeroBalances = (balances: readonly MoneyBody[]) =>
  balances.filter((balance) => balance.amount_minor !== 0)

const dominantBalance = (balances: readonly MoneyBody[]) =>
  [...nonZeroBalances(balances)].sort(
    (left, right) => Math.abs(right.amount_minor) - Math.abs(left.amount_minor)
  )[0] ?? null

const groupNamesById = (groups: readonly ShellGroup[]) =>
  new Map(groups.map((group) => [group.id, group.name]))

const attributedGroups = (
  suggestions: readonly SuggestionBody[],
  meId: string,
  groups: readonly ShellGroup[]
) => {
  const names = groupNamesById(groups)
  const attribution = new Map<string, string>()

  for (const suggestion of suggestions) {
    const other = suggestion.from.id === meId ? suggestion.to : suggestion.from
    const groupName = suggestion.group_id
      ? names.get(suggestion.group_id)
      : undefined
    if (groupName && !attribution.has(other.id)) {
      attribution.set(other.id, groupName)
    }
  }

  return attribution
}

export const dashboardPeople = (
  friends: readonly FriendBalanceBody[] | null | undefined,
  suggestions: readonly SuggestionBody[] | null | undefined,
  groups: readonly ShellGroup[],
  meId: string
): DashboardPeople => {
  const attribution = attributedGroups(suggestions ?? [], meId, groups)
  const owesYou: DashboardPerson[] = []
  const youOwe: DashboardPerson[] = []
  const settled: DashboardPerson[] = []

  for (const friend of friends ?? []) {
    const all = friend.balances ?? []
    const active = nonZeroBalances(all)
    const dominant = dominantBalance(all)
    const row: DashboardPerson = {
      balances: active,
      groupName: attribution.get(friend.person.id) ?? null,
      person: friend.person,
    }

    if (!dominant) {
      settled.push(row)
      continue
    }

    if (dominant.amount_minor > 0) {
      owesYou.push(row)
    } else {
      youOwe.push(row)
    }
  }

  const byMagnitude = (left: DashboardPerson, right: DashboardPerson) => {
    const magnitude = (person: DashboardPerson) =>
      person.balances.reduce(
        (sum, balance) => sum + Math.abs(balance.amount_minor),
        0
      )
    return magnitude(right) - magnitude(left)
  }

  return {
    owesYou: owesYou.sort(byMagnitude),
    settled: settled.sort((left, right) =>
      left.person.name.localeCompare(right.person.name)
    ),
    youOwe: youOwe.sort(byMagnitude),
  }
}

export const dashboardSuggestions = (
  suggestions: readonly SuggestionBody[] | null | undefined,
  groups: readonly ShellGroup[],
  meId: string,
  limit = 5
): DashboardSuggestion[] => {
  const names = groupNamesById(groups)

  return (suggestions ?? [])
    .map((suggestion): DashboardSuggestion => {
      const iOwe = suggestion.from.id === meId

      return {
        amountMinor: suggestion.amount_minor,
        currency: suggestion.currency,
        direction: iOwe ? "owe" : "owed",
        groupId: suggestion.group_id,
        groupName: suggestion.group_id
          ? (names.get(suggestion.group_id) ?? null)
          : null,
        person: iOwe ? suggestion.to : suggestion.from,
      }
    })
    .sort((left, right) => {
      if (left.direction !== right.direction) {
        return left.direction === "owe" ? -1 : 1
      }

      return right.amountMinor - left.amountMinor
    })
    .slice(0, limit)
}

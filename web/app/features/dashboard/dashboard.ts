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
  groupNames: string[]
  person: Person
}

export type DashboardPeople = {
  owesYou: DashboardPerson[]
  settled: DashboardPerson[]
  youOwe: DashboardPerson[]
}

export type PeopleTotal = {
  amountMinor: number
  currency: string
}

export type BalanceDirection = "owe" | "owed"

export type CardFigure = {
  approximate: boolean
  currency: string
  value: number
}

export type SuggestionDirection = BalanceDirection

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

  const activeCurrencies = new Set(
    rows
      .filter(
        (row) => row.owedMinor !== 0 || row.oweMinor !== 0 || row.netMinor !== 0
      )
      .map((row) => row.currency)
  )

  return {
    converted,
    defaultCurrency,
    mixedCurrencies: activeCurrencies.size > 1,
    ratesDate: balances?.converted?.rates_date ?? null,
    rows,
  }
}

const groupNamesById = (groups: readonly ShellGroup[]) =>
  new Map(groups.map((group) => [group.id, group.name]))

type GroupedAttribution = Record<BalanceDirection, string[]>

const attributedGroups = (
  suggestions: readonly SuggestionBody[],
  meId: string,
  groups: readonly ShellGroup[]
) => {
  const names = groupNamesById(groups)
  const attribution = new Map<string, GroupedAttribution>()

  for (const suggestion of suggestions) {
    const iOwe = suggestion.from.id === meId
    const other = iOwe ? suggestion.to : suggestion.from
    const direction: BalanceDirection = iOwe ? "owe" : "owed"
    const groupName = suggestion.group_id
      ? (names.get(suggestion.group_id) ?? "Group")
      : "Direct"
    const known = attribution.get(other.id) ?? { owe: [], owed: [] }
    if (!known[direction].includes(groupName)) {
      attribution.set(other.id, {
        ...known,
        [direction]: [...known[direction], groupName],
      })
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
    const grouped = attribution.get(friend.person.id)
    const owed = (friend.balances ?? []).filter(
      (balance) => balance.amount_minor > 0
    )
    const owe = (friend.balances ?? []).filter(
      (balance) => balance.amount_minor < 0
    )

    if (owed.length === 0 && owe.length === 0) {
      settled.push({
        balances: [],
        groupNames: [...(grouped?.owed ?? []), ...(grouped?.owe ?? [])],
        person: friend.person,
      })
      continue
    }

    if (owed.length > 0) {
      owesYou.push({
        balances: owed,
        groupNames: grouped?.owed ?? [],
        person: friend.person,
      })
    }

    if (owe.length > 0) {
      youOwe.push({
        balances: owe,
        groupNames: grouped?.owe ?? [],
        person: friend.person,
      })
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

export const cardTotals = (
  people: readonly DashboardPerson[]
): PeopleTotal[] => {
  const totals = new Map<string, number>()
  for (const person of people) {
    for (const balance of person.balances) {
      totals.set(
        balance.currency,
        (totals.get(balance.currency) ?? 0) + Math.abs(balance.amount_minor)
      )
    }
  }

  return [...totals]
    .map(([currency, amountMinor]) => ({ amountMinor, currency }))
    .sort((left, right) => left.currency.localeCompare(right.currency))
}

export const cardFigure = (
  figures: DashboardFigures,
  direction: BalanceDirection
): CardFigure | null => {
  const converted = figures.converted
  if (!converted) {
    return null
  }

  const value = direction === "owed" ? converted.owedMinor : converted.oweMinor

  return {
    approximate: figures.mixedCurrencies && value !== 0,
    currency: converted.currency,
    value,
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

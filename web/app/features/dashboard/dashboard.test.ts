import { describe, expect, it } from "vitest"
import type { ShellGroup } from "~/features/shell/shell-data"
import type {
  CurrencyTotalBody,
  FriendBalanceBody,
  MoneyBody,
  Person,
  SuggestionBody,
} from "~/generated/api/model"

import {
  type BalancesInput,
  dashboardFigures,
  dashboardPeople,
  dashboardSuggestions,
} from "./dashboard"

const meId = "01a2170c-a600-7820-9233-aa834afaa0f4"

const person = (id: string, name: string): Person => ({
  avatar_url: "",
  email: null,
  id,
  is_placeholder: false,
  name,
})

const me = person(meId, "Dev User")

const groups: ShellGroup[] = [
  { balance: null, id: "g1", kind: "trip", name: "Lisbon trip" },
  { balance: null, id: "g2", kind: "home", name: "Maple Street" },
]

const total = (
  currency: string,
  owed: number,
  owe: number,
  net: number
): CurrencyTotalBody => ({
  currency,
  i_owe_minor: owe,
  net_minor: net,
  owed_to_me_minor: owed,
})

const friend = (
  id: string,
  name: string,
  balances: MoneyBody[]
): FriendBalanceBody => ({
  balances,
  person: person(id, name),
})

const suggestion = (
  from: Person,
  to: Person,
  amountMinor: number,
  groupId: string | null,
  currency = "USD"
): SuggestionBody => ({
  amount_minor: amountMinor,
  currency,
  from,
  group_id: groupId,
  to,
})

describe("dashboardFigures", () => {
  it("uses the converted totals and marks the rates date", () => {
    const balances: BalancesInput = {
      converted: {
        currency: "USD",
        i_owe_minor: 3684,
        net_minor: 526,
        owed_to_me_minor: 4210,
        rates_date: "2026-11-26",
      },
      totals: [total("USD", 4210, 3684, 526)],
    }

    expect(dashboardFigures(balances, "USD")).toEqual({
      converted: {
        currency: "USD",
        netMinor: 526,
        owedMinor: 4210,
        oweMinor: 3684,
      },
      defaultCurrency: "USD",
      mixedCurrencies: false,
      ratesDate: "2026-11-26",
      rows: [
        {
          currency: "USD",
          netMinor: 526,
          owedMinor: 4210,
          oweMinor: 3684,
        },
      ],
    })
  })

  it("flags mixed currencies when there is more than one total", () => {
    const balances: BalancesInput = {
      converted: {
        currency: "USD",
        i_owe_minor: 0,
        net_minor: 1000,
        owed_to_me_minor: 1000,
        rates_date: "2026-11-26",
      },
      totals: [total("USD", 1000, 0, 1000), total("EUR", 500, 0, 500)],
    }

    expect(dashboardFigures(balances, "USD").mixedCurrencies).toBe(true)
  })

  it("returns per-currency rows when conversion is unavailable", () => {
    const balances: BalancesInput = {
      converted: null,
      totals: [total("JPY", 0, 0, 0)],
    }

    expect(dashboardFigures(balances, "USD")).toMatchObject({
      converted: null,
      mixedCurrencies: false,
      ratesDate: null,
      rows: [{ currency: "JPY", netMinor: 0, owedMinor: 0, oweMinor: 0 }],
    })
  })

  it("handles an empty ledger", () => {
    expect(dashboardFigures({ converted: null, totals: [] }, "USD")).toEqual({
      converted: null,
      defaultCurrency: "USD",
      mixedCurrencies: false,
      ratesDate: null,
      rows: [],
    })
    expect(dashboardFigures(null, "USD").rows).toEqual([])
  })
})

describe("dashboardPeople", () => {
  const friends = [
    friend("f1", "Sam Rivera", [{ amount_minor: 4210, currency: "USD" }]),
    friend("f2", "Alex Chen", [{ amount_minor: -2385, currency: "USD" }]),
    friend("f3", "Priya Nair", []),
    friend("f4", "Jordan Blake", [{ amount_minor: 1299, currency: "USD" }]),
  ]

  const suggestions = [
    suggestion(person("f1", "Sam Rivera"), me, 4210, "g1"),
    suggestion(me, person("f2", "Alex Chen"), 2385, "g2"),
    suggestion(person("f4", "Jordan Blake"), me, 1299, null),
  ]

  it("partitions people and attributes the group behind each balance", () => {
    const people = dashboardPeople(friends, suggestions, groups, meId)

    expect(
      people.owesYou.map((row) => [row.person.name, row.groupName])
    ).toEqual([
      ["Sam Rivera", "Lisbon trip"],
      ["Jordan Blake", null],
    ])
    expect(
      people.youOwe.map((row) => [row.person.name, row.groupName])
    ).toEqual([["Alex Chen", "Maple Street"]])
    expect(people.settled.map((row) => row.person.name)).toEqual(["Priya Nair"])
  })

  it("keeps every currency and sorts each side by magnitude", () => {
    const people = dashboardPeople(
      [
        friend("f1", "Sam Rivera", [
          { amount_minor: 1000, currency: "USD" },
          { amount_minor: -500, currency: "EUR" },
        ]),
        friend("f2", "Alex Chen", [{ amount_minor: 900, currency: "USD" }]),
        friend("f3", "Priya Nair", [{ amount_minor: 1600, currency: "EUR" }]),
      ],
      [],
      groups,
      meId
    )

    expect(people.owesYou.map((row) => row.person.name)).toEqual([
      "Priya Nair",
      "Sam Rivera",
      "Alex Chen",
    ])
    expect(people.owesYou[1].balances).toEqual([
      { amount_minor: 1000, currency: "USD" },
      { amount_minor: -500, currency: "EUR" },
    ])
  })

  it("returns empty columns for no friends", () => {
    expect(dashboardPeople([], [], groups, meId)).toEqual({
      owesYou: [],
      settled: [],
      youOwe: [],
    })
  })
})

describe("dashboardSuggestions", () => {
  const suggestions = [
    suggestion(person("f1", "Sam Rivera"), me, 4210, "g1"),
    suggestion(me, person("f2", "Alex Chen"), 2385, "g2"),
    suggestion(person("f3", "Priya Nair"), me, 1299, null),
  ]

  it("turns suggestions into directions and keeps group names", () => {
    expect(
      dashboardSuggestions(suggestions, groups, meId).map((row) => [
        row.person.name,
        row.direction,
        row.amountMinor,
        row.groupName,
      ])
    ).toEqual([
      ["Alex Chen", "owe", 2385, "Maple Street"],
      ["Sam Rivera", "owed", 4210, "Lisbon trip"],
      ["Priya Nair", "owed", 1299, null],
    ])
  })

  it("limits the strip to five suggestions", () => {
    const many = Array.from({ length: 8 }, (_, index) =>
      suggestion(person(`p${index}`, `Person ${index}`), me, 100 + index, null)
    )

    expect(dashboardSuggestions(many, groups, meId)).toHaveLength(5)
  })
})

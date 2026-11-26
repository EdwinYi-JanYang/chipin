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
  cardFigure,
  cardTotals,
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

  const convertedTo = (currency: string, net: number): BalancesInput => ({
    converted: {
      currency,
      i_owe_minor: 0,
      net_minor: net,
      owed_to_me_minor: net,
      rates_date: "2026-11-26",
    },
    totals: [],
  })

  it("flags mixed currencies when more than one currency holds a balance", () => {
    const balances: BalancesInput = {
      ...convertedTo("USD", 1500),
      totals: [total("USD", 1000, 0, 1000), total("EUR", 500, 0, 500)],
    }

    expect(dashboardFigures(balances, "USD").mixedCurrencies).toBe(true)
  })

  it("is not mixed when the extra currencies are settled", () => {
    const balances: BalancesInput = {
      ...convertedTo("USD", 1000),
      totals: [total("USD", 1000, 0, 1000), total("EUR", 0, 0, 0)],
    }

    expect(dashboardFigures(balances, "USD").mixedCurrencies).toBe(false)
  })

  it("is not mixed for a single foreign currency listed in the default", () => {
    const balances: BalancesInput = {
      ...convertedTo("USD", 1000),
      totals: [total("USD", 0, 0, 0), total("EUR", 900, 0, 900)],
    }

    expect(dashboardFigures(balances, "USD").mixedCurrencies).toBe(false)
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
      people.owesYou.map((row) => [row.person.name, row.groupNames])
    ).toEqual([
      ["Sam Rivera", ["Lisbon trip"]],
      ["Jordan Blake", ["Direct"]],
    ])
    expect(
      people.youOwe.map((row) => [row.person.name, row.groupNames])
    ).toEqual([["Alex Chen", ["Maple Street"]]])
    expect(people.settled.map((row) => row.person.name)).toEqual(["Priya Nair"])
  })

  it("keeps every currency and sorts each card by magnitude", () => {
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
    ])
    expect(people.youOwe.map((row) => row.person.name)).toEqual(["Sam Rivera"])
    expect(people.youOwe[0].balances).toEqual([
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

  it("places a friend with both directions in both cards", () => {
    const alex = person("f9", "Alex Chen")
    const people = dashboardPeople(
      [
        friend("f9", "Alex Chen", [
          { amount_minor: 12773, currency: "EUR" },
          { amount_minor: -78031, currency: "USD" },
        ]),
      ],
      [
        suggestion(alex, me, 12773, "g1", "EUR"),
        suggestion(me, alex, 78031, "g2"),
      ],
      groups,
      meId
    )

    expect(people.owesYou).toEqual([
      {
        balances: [{ amount_minor: 12773, currency: "EUR" }],
        groupNames: ["Lisbon trip"],
        person: alex,
      },
    ])
    expect(people.youOwe).toEqual([
      {
        balances: [{ amount_minor: -78031, currency: "USD" }],
        groupNames: ["Maple Street"],
        person: alex,
      },
    ])
    expect(people.settled).toEqual([])
  })

  it("names a group under both directions when it holds both", () => {
    const sam = person("f1", "Sam Rivera")
    const people = dashboardPeople(
      [
        friend("f1", "Sam Rivera", [
          { amount_minor: 1000, currency: "EUR" },
          { amount_minor: -500, currency: "USD" },
        ]),
      ],
      [suggestion(sam, me, 1000, "g1", "EUR"), suggestion(me, sam, 500, "g1")],
      groups,
      meId
    )

    expect(people.owesYou[0].groupNames).toEqual(["Lisbon trip"])
    expect(people.youOwe[0].groupNames).toEqual(["Lisbon trip"])
  })

  it("lists every group behind a balance once, in suggestion order", () => {
    const people = dashboardPeople(
      [
        friend("f1", "Sam Rivera", [
          { amount_minor: 1000, currency: "USD" },
          { amount_minor: 500, currency: "EUR" },
        ]),
      ],
      [
        suggestion(person("f1", "Sam Rivera"), me, 1000, "g2"),
        suggestion(person("f1", "Sam Rivera"), me, 500, "g1", "EUR"),
        suggestion(person("f1", "Sam Rivera"), me, 100, "g2"),
        suggestion(person("f1", "Sam Rivera"), me, 200, null),
      ],
      groups,
      meId
    )

    expect(people.owesYou[0].groupNames).toEqual([
      "Maple Street",
      "Lisbon trip",
      "Direct",
    ])
  })
})

describe("cardTotals", () => {
  it("sums the absolute balances per currency", () => {
    const people = dashboardPeople(
      [
        friend("f1", "Sam Rivera", [
          { amount_minor: 1000, currency: "USD" },
          { amount_minor: 700, currency: "EUR" },
        ]),
        friend("f2", "Alex Chen", [
          { amount_minor: -400, currency: "USD" },
          { amount_minor: -300, currency: "EUR" },
        ]),
      ],
      [],
      groups,
      meId
    )

    expect(cardTotals(people.owesYou)).toEqual([
      { amountMinor: 700, currency: "EUR" },
      { amountMinor: 1000, currency: "USD" },
    ])
    expect(cardTotals(people.youOwe)).toEqual([
      { amountMinor: 300, currency: "EUR" },
      { amountMinor: 400, currency: "USD" },
    ])
  })
})

describe("card figures", () => {
  const alex = person("f9", "Alex Chen")
  const sam = person("f1", "Sam Rivera")
  const balances: BalancesInput = {
    converted: {
      currency: "USD",
      i_owe_minor: 116652,
      net_minor: -95179,
      owed_to_me_minor: 21473,
      rates_date: "2026-11-26",
    },
    totals: [
      total("EUR", 12773, 0, 12773),
      total("JPY", 2400, 0, 2400),
      total("USD", 6000, 116652, -110652),
    ],
  }
  const friends = [
    friend("f9", "Alex Chen", [
      { amount_minor: 12773, currency: "EUR" },
      { amount_minor: -78031, currency: "USD" },
    ]),
    friend("f1", "Sam Rivera", [{ amount_minor: -38621, currency: "USD" }]),
    friend("f2", "Jordan Blake", [{ amount_minor: 6000, currency: "USD" }]),
    friend("f3", "Priya Nair", [{ amount_minor: 2400, currency: "JPY" }]),
  ]
  const suggestions = [
    suggestion(alex, me, 12773, "g1", "EUR"),
    suggestion(me, alex, 78031, "g2"),
    suggestion(me, sam, 38621, "g2"),
    suggestion(person("f2", "Jordan Blake"), me, 6000, null),
    suggestion(person("f3", "Priya Nair"), me, 2400, null, "JPY"),
  ]

  it("adds each card back up to the top figures", () => {
    const figures = dashboardFigures(balances, "USD")
    const people = dashboardPeople(friends, suggestions, groups, meId)
    const owed = cardTotals(people.owesYou)
    const owe = cardTotals(people.youOwe)

    for (const row of figures.rows) {
      const owedInCurrency =
        owed.find((entry) => entry.currency === row.currency)?.amountMinor ?? 0
      const oweInCurrency =
        owe.find((entry) => entry.currency === row.currency)?.amountMinor ?? 0
      expect(owedInCurrency).toBe(row.owedMinor)
      expect(oweInCurrency).toBe(row.oweMinor)
    }

    expect(cardFigure(figures, "owed")).toEqual({
      approximate: true,
      currency: "USD",
      value: 21473,
    })
    expect(cardFigure(figures, "owe")).toEqual({
      approximate: true,
      currency: "USD",
      value: 116652,
    })
  })

  it("shows the same figure as the matching top line", () => {
    const figures = dashboardFigures(balances, "USD")
    const people = dashboardPeople(friends, suggestions, groups, meId)

    expect(cardFigure(figures, "owed")?.value).toBe(
      figures.converted?.owedMinor
    )
    expect(cardFigure(figures, "owe")?.value).toBe(figures.converted?.oweMinor)
    expect(people.owesYou.map((row) => row.person.name)).toEqual([
      "Alex Chen",
      "Jordan Blake",
      "Priya Nair",
    ])
    expect(people.youOwe.map((row) => row.person.name)).toEqual([
      "Alex Chen",
      "Sam Rivera",
    ])
  })

  it("has no figure to show when conversion is unavailable", () => {
    const figures = dashboardFigures({ converted: null, totals: [] }, "USD")

    expect(cardFigure(figures, "owed")).toBeNull()
    expect(cardFigure(figures, "owe")).toBeNull()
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

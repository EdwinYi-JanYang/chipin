import { describe, expect, it } from "vitest"

import type { ShellFriend, ShellGroup } from "~/features/shell/shell-data"

import {
  dashboardFigures,
  groupForBalance,
  peopleByBalance,
  settlementSuggestions,
} from "./dashboard"

const group = (
  id: string,
  name: string,
  amountMinor: number,
  currency = "USD"
): ShellGroup => ({
  balance: { amountMinor, currency },
  id,
  kind: "other",
  name,
})

const friend = (
  id: string,
  name: string,
  amountMinor: number,
  currency = "USD"
): ShellFriend => ({
  avatarUrl: "",
  balance: { amountMinor, currency },
  id,
  isPlaceholder: false,
  name,
})

const groups = [
  group("g1", "Lisbon trip", 4210),
  group("g2", "Maple Street", -2385),
  group("g3", "Sunday suppers", 0),
  group("g4", "Cabin weekend", -1299),
]

describe("dashboardFigures", () => {
  it("splits owed and owing balances and nets them", () => {
    expect(dashboardFigures(groups, "USD")).toEqual({
      currency: "USD",
      mixedCurrencies: false,
      netMinor: 526,
      owedMinor: 4210,
      oweMinor: 3684,
    })
  })

  it("ignores zero and foreign balances but flags mixed currencies", () => {
    expect(
      dashboardFigures(
        [group("g1", "Trip", 1000), group("g2", "Tokyo", -500, "JPY")],
        "USD"
      )
    ).toEqual({
      currency: "USD",
      mixedCurrencies: true,
      netMinor: 1000,
      owedMinor: 1000,
      oweMinor: 0,
    })
  })

  it("returns zero figures for an empty ledger", () => {
    expect(dashboardFigures([], "USD")).toMatchObject({
      netMinor: 0,
      owedMinor: 0,
      oweMinor: 0,
    })
  })
})

describe("settlementSuggestions", () => {
  const friends = [
    friend("f1", "Sam Rivera", 4210),
    friend("f2", "Alex Chen", -2385),
    friend("f3", "Priya Nair", 0),
    friend("f4", "Jordan Blake", -1299),
  ]

  it("puts people you owe first and sorts each direction by amount", () => {
    expect(
      settlementSuggestions(friends, groups).map((suggestion) => [
        suggestion.friend.name,
        suggestion.direction,
        suggestion.amountMinor,
        suggestion.group?.name,
      ])
    ).toEqual([
      ["Alex Chen", "owe", 2385, "Maple Street"],
      ["Jordan Blake", "owe", 1299, "Cabin weekend"],
      ["Sam Rivera", "owed", 4210, "Lisbon trip"],
    ])
  })

  it("skips settled friends and respects the limit", () => {
    expect(settlementSuggestions(friends, groups, 1)).toHaveLength(1)
    expect(
      settlementSuggestions([friend("f3", "Priya Nair", 0)], groups)
    ).toEqual([])
  })
})

describe("peopleByBalance", () => {
  it("partitions people into owes you, you owe, and settled", () => {
    const people = peopleByBalance([
      friend("f1", "Sam Rivera", 4210),
      friend("f2", "Alex Chen", -2385),
      friend("f3", "Priya Nair", 0),
    ])

    expect(people.owesYou.map((person) => person.name)).toEqual(["Sam Rivera"])
    expect(people.youOwe.map((person) => person.name)).toEqual(["Alex Chen"])
    expect(people.settled.map((person) => person.name)).toEqual(["Priya Nair"])
  })
})

describe("groupForBalance", () => {
  it("finds the group with the same signed balance", () => {
    expect(
      groupForBalance({ amountMinor: -2385, currency: "USD" }, groups)?.name
    ).toBe("Maple Street")
    expect(groupForBalance(null, groups)).toBeNull()
  })
})

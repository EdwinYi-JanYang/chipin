import { describe, expect, it } from "vitest"

import type { FriendBalanceResponseBody } from "~/generated/api/model"

import {
  friendBalanceLines,
  isSettledWith,
  outstandingBalances,
  owesMe,
} from "./friend"

const person = {
  avatar_url: "",
  email: null,
  id: "01a2170c-a600-7820-9233-aa834afaa0f4",
  is_placeholder: false,
  name: "Sam Rivera",
}

const body = (
  overrides: Partial<FriendBalanceResponseBody>
): FriendBalanceResponseBody => ({
  balances: [],
  direct: [],
  groups: [],
  person,
  ...overrides,
})

describe("outstandingBalances", () => {
  it("drops zero balances in every currency", () => {
    expect(
      outstandingBalances([
        { amount_minor: 0, currency: "USD" },
        { amount_minor: 1200, currency: "EUR" },
      ])
    ).toEqual([{ amount_minor: 1200, currency: "EUR" }])
    expect(outstandingBalances(null)).toEqual([])
  })
})

describe("friendBalanceLines", () => {
  it("lists groups with money in them and the direct line", () => {
    const lines = friendBalanceLines(
      body({
        direct: [{ amount_minor: -500, currency: "USD" }],
        groups: [
          {
            balances: [{ amount_minor: 154500, currency: "USD" }],
            group_id: "g1",
            group_name: "Lisbon trip",
          },
          {
            balances: [{ amount_minor: 0, currency: "USD" }],
            group_id: "g2",
            group_name: "Maple Street",
          },
        ],
      })
    )

    expect(
      lines.map((line) => [line.groupId, line.groupName, line.balances])
    ).toEqual([
      ["g1", "Lisbon trip", [{ amount_minor: 154500, currency: "USD" }]],
      [null, null, [{ amount_minor: -500, currency: "USD" }]],
    ])
  })

  it("has no lines when everything is settled", () => {
    expect(
      friendBalanceLines(
        body({
          direct: [{ amount_minor: 0, currency: "USD" }],
          groups: [
            {
              balances: [{ amount_minor: 0, currency: "USD" }],
              group_id: "g1",
              group_name: "Lisbon trip",
            },
          ],
        })
      )
    ).toEqual([])
  })
})

describe("balance helpers", () => {
  it("recognises a settled friend", () => {
    expect(isSettledWith([])).toBe(true)
    expect(isSettledWith([{ amount_minor: 0, currency: "USD" }])).toBe(true)
    expect(isSettledWith([{ amount_minor: -1, currency: "USD" }])).toBe(false)
  })

  it("knows when the friend owes me in some currency", () => {
    expect(owesMe([{ amount_minor: 1200, currency: "USD" }])).toBe(true)
    expect(owesMe([{ amount_minor: -1200, currency: "USD" }])).toBe(false)
    expect(
      owesMe([
        { amount_minor: -1200, currency: "USD" },
        { amount_minor: 300, currency: "EUR" },
      ])
    ).toBe(true)
  })
})

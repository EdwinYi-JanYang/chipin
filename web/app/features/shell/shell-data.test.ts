import { describe, expect, it } from "vitest"

import type { FriendBalanceBody, GroupBody } from "~/generated/api/model"

import {
  buildShellData,
  shellBalance,
  shellGroupKind,
  toShellFriends,
  toShellGroups,
} from "./shell-data"

const group = (id: string, name: string, kind = "trip"): GroupBody => ({
  archived_at: null,
  created_at: "2026-11-01T10:00:00Z",
  default_currency: "USD",
  id,
  invite_url: "/join/token",
  kind,
  members: [],
  name,
  simplify_debts: true,
})

const friend = (id: string, name: string) => ({
  avatar_url: "",
  email: null,
  id,
  is_placeholder: false,
  name,
})

describe("shellBalance", () => {
  it("takes the first non-zero amount", () => {
    expect(
      shellBalance([
        { amount_minor: 0, currency: "USD" },
        { amount_minor: -1200, currency: "EUR" },
      ])
    ).toEqual({ amountMinor: -1200, currency: "EUR" })
  })

  it("is null when everything is settled or missing", () => {
    expect(shellBalance([{ amount_minor: 0, currency: "USD" }])).toBeNull()
    expect(shellBalance(null)).toBeNull()
  })
})

describe("shellGroupKind", () => {
  it("keeps known kinds and falls back to other", () => {
    expect(shellGroupKind("home")).toBe("home")
    expect(shellGroupKind("couple")).toBe("couple")
    expect(shellGroupKind("office")).toBe("other")
  })
})

describe("toShellGroups", () => {
  it("joins group balances by id", () => {
    expect(
      toShellGroups(
        [group("g1", "Lisbon trip"), group("g2", "Maple Street", "home")],
        [
          {
            balances: [{ amount_minor: 4210, currency: "USD" }],
            group_id: "g1",
          },
          { balances: [{ amount_minor: 0, currency: "USD" }], group_id: "g2" },
        ]
      )
    ).toEqual([
      {
        balance: { amountMinor: 4210, currency: "USD" },
        id: "g1",
        kind: "trip",
        name: "Lisbon trip",
      },
      { balance: null, id: "g2", kind: "home", name: "Maple Street" },
    ])
  })
})

describe("toShellFriends", () => {
  it("joins friend balances by person id and keeps the order", () => {
    const balances: FriendBalanceBody[] = [
      {
        balances: [{ amount_minor: -2385, currency: "USD" }],
        person: friend("f2", "Alex Chen"),
      },
    ]

    expect(
      toShellFriends(
        [friend("f1", "Sam Rivera"), friend("f2", "Alex Chen")],
        balances
      )
    ).toEqual([
      {
        avatarUrl: "",
        balance: null,
        id: "f1",
        isPlaceholder: false,
        name: "Sam Rivera",
      },
      {
        avatarUrl: "",
        balance: { amountMinor: -2385, currency: "USD" },
        id: "f2",
        isPlaceholder: false,
        name: "Alex Chen",
      },
    ])
  })
})

describe("buildShellData", () => {
  it("assembles the shell from API bodies", () => {
    const shell = buildShellData({
      balances: {
        friends: [
          {
            balances: [{ amount_minor: 4210, currency: "USD" }],
            person: friend("f1", "Sam Rivera"),
          },
        ],
        groups: [
          {
            balances: [{ amount_minor: -900, currency: "USD" }],
            group_id: "g1",
          },
        ],
      },
      friends: [friend("f1", "Sam Rivera")],
      groups: [group("g1", "Lisbon trip")],
      me: {
        defaultCurrency: "USD",
        email: "dev@chipin.local",
        id: "me",
        name: "Dev User",
      },
      unreadCount: 3,
    })

    expect(shell.unreadCount).toBe(3)
    expect(shell.me.name).toBe("Dev User")
    expect(shell.friends[0].balance).toEqual({
      amountMinor: 4210,
      currency: "USD",
    })
    expect(shell.groups[0].balance).toEqual({
      amountMinor: -900,
      currency: "USD",
    })
  })
})

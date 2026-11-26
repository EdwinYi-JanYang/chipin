import { describe, expect, it } from "vitest"

import {
  activeExpensesFilters,
  csvExportHref,
  EMPTY_EXPENSES_FILTERS,
  expenseListFilters,
  expensesSearchParams,
  parseExpensesSearch,
} from "./expenses-search"

describe("parseExpensesSearch", () => {
  it("reads every filter from the URL", () => {
    const filters = parseExpensesSearch(
      new URLSearchParams(
        "q=pizza&group=g1&person=p1&category=dining&from=2026-11-01&to=2026-11-30&kind=payment&deleted=1"
      )
    )

    expect(filters).toEqual({
      category: "dining",
      dateFrom: "2026-11-01",
      dateTo: "2026-11-30",
      groupId: "g1",
      includeDeleted: true,
      kind: "payment",
      personId: "p1",
      q: "pizza",
    })
  })

  it("drops values the API would reject", () => {
    const filters = parseExpensesSearch(
      new URLSearchParams(
        "kind=refund&from=lastweek&to=2026-13-40&deleted=maybe"
      )
    )

    expect(filters.kind).toBe("")
    expect(filters.dateFrom).toBe("")
    expect(filters.dateTo).toBe("")
    expect(filters.includeDeleted).toBe(false)
  })
})

describe("expensesSearchParams", () => {
  it("omits defaults and round-trips the rest", () => {
    const filters = {
      ...EMPTY_EXPENSES_FILTERS,
      category: "dining",
      groupId: "g1",
      includeDeleted: true,
      kind: "expense",
      q: "pizza",
    }

    expect(expensesSearchParams(filters).toString()).toBe(
      "q=pizza&group=g1&category=dining&kind=expense&deleted=1"
    )
    expect(parseExpensesSearch(expensesSearchParams(filters))).toEqual(filters)
    expect(expensesSearchParams(EMPTY_EXPENSES_FILTERS).toString()).toBe("")
  })
})

describe("expenseListFilters", () => {
  it("maps the URL filters onto the list endpoint", () => {
    expect(
      expenseListFilters({
        ...EMPTY_EXPENSES_FILTERS,
        dateFrom: "2026-11-01",
        groupId: "g1",
        includeDeleted: true,
        personId: "p1",
        q: "  pizza  ",
      })
    ).toEqual({
      date_from: "2026-11-01",
      group_id: "g1",
      include_deleted: true,
      person_id: "p1",
      q: "pizza",
    })
  })

  it("omits every empty filter", () => {
    expect(expenseListFilters(EMPTY_EXPENSES_FILTERS)).toEqual({
      category: undefined,
      date_from: undefined,
      date_to: undefined,
      group_id: undefined,
      include_deleted: undefined,
      kind: undefined,
      person_id: undefined,
      q: undefined,
    })
  })
})

describe("activeExpensesFilters", () => {
  it("counts the filters that narrow the list", () => {
    expect(activeExpensesFilters(EMPTY_EXPENSES_FILTERS)).toBe(0)
    expect(
      activeExpensesFilters({
        ...EMPTY_EXPENSES_FILTERS,
        includeDeleted: true,
        q: "  ",
        kind: "payment",
      })
    ).toBe(2)
  })
})

describe("csvExportHref", () => {
  it("exports the current group or everything", () => {
    expect(csvExportHref(EMPTY_EXPENSES_FILTERS)).toBe(
      "/v1/export/expenses.csv"
    )
    expect(csvExportHref({ ...EMPTY_EXPENSES_FILTERS, groupId: "g 1" })).toBe(
      "/v1/export/expenses.csv?group_id=g%201"
    )
  })
})

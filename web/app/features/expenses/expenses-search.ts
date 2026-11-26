import type { GetV1ExpensesParams } from "~/generated/api/model"

export type ExpensesFilters = {
  q: string
  groupId: string
  personId: string
  category: string
  kind: string
  dateFrom: string
  dateTo: string
  includeDeleted: boolean
}

export const EMPTY_EXPENSES_FILTERS: ExpensesFilters = {
  category: "",
  dateFrom: "",
  dateTo: "",
  groupId: "",
  includeDeleted: false,
  kind: "",
  personId: "",
  q: "",
}

const KINDS = ["expense", "payment"] as const
const DATE_PATTERN = /^(\d{4})-(\d{2})-(\d{2})$/

const isDateValue = (value: string) => {
  const match = DATE_PATTERN.exec(value)
  if (!match) {
    return false
  }
  const month = Number(match[2])
  const day = Number(match[3])
  return month >= 1 && month <= 12 && day >= 1 && day <= 31
}

const stringParam = (params: URLSearchParams, key: string) =>
  (params.get(key) ?? "").trim()

export const parseExpensesSearch = (
  params: URLSearchParams
): ExpensesFilters => {
  const kind = stringParam(params, "kind")
  const dateFrom = stringParam(params, "from")
  const dateTo = stringParam(params, "to")
  const deleted = stringParam(params, "deleted")

  return {
    category: stringParam(params, "category"),
    dateFrom: isDateValue(dateFrom) ? dateFrom : "",
    dateTo: isDateValue(dateTo) ? dateTo : "",
    groupId: stringParam(params, "group"),
    includeDeleted: deleted === "1" || deleted === "true",
    kind: (KINDS as readonly string[]).includes(kind) ? kind : "",
    personId: stringParam(params, "person"),
    q: stringParam(params, "q"),
  }
}

export const expensesSearchParams = (filters: ExpensesFilters) => {
  const params = new URLSearchParams()
  if (filters.q !== "") {
    params.set("q", filters.q)
  }
  if (filters.groupId !== "") {
    params.set("group", filters.groupId)
  }
  if (filters.personId !== "") {
    params.set("person", filters.personId)
  }
  if (filters.category !== "") {
    params.set("category", filters.category)
  }
  if (filters.dateFrom !== "") {
    params.set("from", filters.dateFrom)
  }
  if (filters.dateTo !== "") {
    params.set("to", filters.dateTo)
  }
  if (filters.kind !== "") {
    params.set("kind", filters.kind)
  }
  if (filters.includeDeleted) {
    params.set("deleted", "1")
  }
  return params
}

export const expenseListFilters = (
  filters: ExpensesFilters
): GetV1ExpensesParams => ({
  category: filters.category || undefined,
  date_from: filters.dateFrom || undefined,
  date_to: filters.dateTo || undefined,
  group_id: filters.groupId || undefined,
  include_deleted: filters.includeDeleted ? true : undefined,
  kind: filters.kind || undefined,
  person_id: filters.personId || undefined,
  q: filters.q.trim() === "" ? undefined : filters.q.trim(),
})

export const activeExpensesFilters = (filters: ExpensesFilters) =>
  [
    filters.q.trim() !== "",
    filters.groupId !== "",
    filters.personId !== "",
    filters.category !== "",
    filters.dateFrom !== "",
    filters.dateTo !== "",
    filters.kind !== "",
    filters.includeDeleted,
  ].filter(Boolean).length

export const csvExportHref = (filters: ExpensesFilters) =>
  filters.groupId === ""
    ? "/v1/export/expenses.csv"
    : `/v1/export/expenses.csv?group_id=${encodeURIComponent(filters.groupId)}`

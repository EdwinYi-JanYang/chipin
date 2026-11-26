import { Download, Plus, Search, SlidersHorizontal } from "lucide-react"
import { useMemo, useState } from "react"
import { useSearchParams } from "react-router"

import { ExpenseList } from "~/components/expense-list"
import { Button, buttonVariants } from "~/components/ui/button"
import { Checkbox } from "~/components/ui/checkbox"
import { Input } from "~/components/ui/input"
import { useExpenseEditor } from "~/features/expense-editor/editor-context"
import {
  activeExpensesFilters,
  csvExportHref,
  EMPTY_EXPENSES_FILTERS,
  type ExpensesFilters,
  expenseListFilters,
  expensesSearchParams,
  parseExpensesSearch,
} from "~/features/expenses/expenses-search"
import {
  useGetV1Categories,
  useGetV1Friends,
  useGetV1Groups,
  useGetV1Me,
} from "~/generated/api/client"
import { successData } from "~/lib/api-response"
import { cn } from "~/lib/utils"

const selectClassName =
  "h-9 w-full rounded-md border border-input bg-card px-2 text-sm"

const KINDS = [
  { label: "Everything", value: "" },
  { label: "Expenses", value: "expense" },
  { label: "Payments", value: "payment" },
] as const

export default function AllExpensesRoute() {
  const [searchParams, setSearchParams] = useSearchParams()
  const filters = useMemo(
    () => parseExpensesSearch(searchParams),
    [searchParams]
  )
  const [filtersOpen, setFiltersOpen] = useState(false)
  const editor = useExpenseEditor()

  const groupsQuery = useGetV1Groups({ include_archived: false })
  const friendsQuery = useGetV1Friends()
  const meQuery = useGetV1Me()
  const categoriesQuery = useGetV1Categories()

  const groups = successData(groupsQuery.data?.data)?.groups ?? []
  const friends = successData(friendsQuery.data?.data)?.friends ?? []
  const me = successData(meQuery.data?.data)
  const categories = successData(categoriesQuery.data?.data)?.categories ?? []

  const active = activeExpensesFilters(filters)
  const listFilters = expenseListFilters(filters)

  const update = (patch: Partial<ExpensesFilters>) => {
    setSearchParams(expensesSearchParams({ ...filters, ...patch }), {
      preventScrollReset: true,
      replace: true,
    })
  }

  return (
    <div className="space-y-5 pt-6 pb-16 lg:pb-0">
      <div className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.18em]">
            Ledger
          </p>
          <h1 className="font-heading font-semibold text-3xl tracking-tight">
            All expenses
          </h1>
          <p className="mt-1 text-muted-foreground text-sm">
            Search and filter every expense and payment you can see.
          </p>
        </div>
        <div className="flex items-center gap-2">
          <a
            className={cn(buttonVariants({ size: "sm", variant: "outline" }))}
            download
            href={csvExportHref(filters)}
          >
            <Download />
            Export CSV
          </a>
          <Button
            onClick={() =>
              editor.open({ groupId: filters.groupId || undefined })
            }
            size="sm"
          >
            <Plus />
            Add expense
          </Button>
        </div>
      </div>

      <div className="rounded-[10px] border border-border bg-card p-3 sm:p-4">
        <div className="flex items-center gap-2">
          <div className="relative flex-1">
            <Search className="pointer-events-none absolute top-1/2 left-2.5 size-4 -translate-y-1/2 text-muted-foreground" />
            <Input
              aria-label="Search expenses"
              className="h-10 pl-8"
              data-search-input
              onChange={(event) => update({ q: event.target.value })}
              onKeyDown={(event) => {
                if (event.key === "Escape") {
                  event.currentTarget.blur()
                }
              }}
              placeholder="Search descriptions and notes"
              value={filters.q}
            />
          </div>
          <Button
            className="sm:hidden"
            onClick={() => setFiltersOpen((open) => !open)}
            size="sm"
            variant="outline"
          >
            <SlidersHorizontal />
            Filters
            {active > 0 ? (
              <span className="inline-flex size-4 items-center justify-center rounded-full bg-primary font-medium text-[10px] text-primary-foreground">
                {active}
              </span>
            ) : null}
          </Button>
        </div>

        <div
          className={cn(
            "mt-3 grid grid-cols-2 gap-2 sm:grid-cols-3 lg:grid-cols-6",
            !filtersOpen && "hidden sm:grid"
          )}
        >
          <label className="space-y-1">
            <span className="block font-medium text-[10px] text-muted-foreground uppercase tracking-[0.12em]">
              Group
            </span>
            <select
              className={selectClassName}
              onChange={(event) => update({ groupId: event.target.value })}
              value={filters.groupId}
            >
              <option value="">All groups</option>
              {groups.map((group) => (
                <option key={group.id} value={group.id}>
                  {group.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-1">
            <span className="block font-medium text-[10px] text-muted-foreground uppercase tracking-[0.12em]">
              Person
            </span>
            <select
              className={selectClassName}
              onChange={(event) => update({ personId: event.target.value })}
              value={filters.personId}
            >
              <option value="">Anyone</option>
              {me ? <option value={me.id}>You</option> : null}
              {friends.map((friend) => (
                <option key={friend.id} value={friend.id}>
                  {friend.name}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-1">
            <span className="block font-medium text-[10px] text-muted-foreground uppercase tracking-[0.12em]">
              Category
            </span>
            <select
              className={selectClassName}
              onChange={(event) => update({ category: event.target.value })}
              value={filters.category}
            >
              <option value="">Every category</option>
              {categories
                .filter((category) => category.id !== "payment")
                .map((category) => (
                  <option key={category.id} value={category.id}>
                    {category.label}
                  </option>
                ))}
            </select>
          </label>

          <label className="space-y-1">
            <span className="block font-medium text-[10px] text-muted-foreground uppercase tracking-[0.12em]">
              Kind
            </span>
            <select
              className={selectClassName}
              onChange={(event) => update({ kind: event.target.value })}
              value={filters.kind}
            >
              {KINDS.map((kind) => (
                <option key={kind.value} value={kind.value}>
                  {kind.label}
                </option>
              ))}
            </select>
          </label>

          <label className="space-y-1">
            <span className="block font-medium text-[10px] text-muted-foreground uppercase tracking-[0.12em]">
              From
            </span>
            <input
              aria-label="From date"
              className={selectClassName}
              onChange={(event) => update({ dateFrom: event.target.value })}
              type="date"
              value={filters.dateFrom}
            />
          </label>

          <label className="space-y-1">
            <span className="block font-medium text-[10px] text-muted-foreground uppercase tracking-[0.12em]">
              To
            </span>
            <input
              aria-label="To date"
              className={selectClassName}
              onChange={(event) => update({ dateTo: event.target.value })}
              type="date"
              value={filters.dateTo}
            />
          </label>
        </div>

        <div className="mt-2 flex items-center gap-3">
          <span className="flex items-center gap-2 whitespace-nowrap text-sm">
            <Checkbox
              aria-label="Include deleted"
              checked={filters.includeDeleted}
              onCheckedChange={(checked) =>
                update({ includeDeleted: checked === true })
              }
            />
            Include deleted
          </span>
          {active > 0 ? (
            <Button
              className="ml-auto shrink-0"
              onClick={() =>
                setSearchParams(new URLSearchParams(), { replace: true })
              }
              size="xs"
              variant="ghost"
            >
              Clear
            </Button>
          ) : null}
        </div>

        {active > 0 ? (
          <p className="mt-2 text-muted-foreground text-xs sm:hidden">
            {active} {active === 1 ? "filter" : "filters"} on ·{" "}
            <button
              className="underline underline-offset-2"
              onClick={() =>
                setSearchParams(expensesSearchParams(EMPTY_EXPENSES_FILTERS), {
                  replace: true,
                })
              }
              type="button"
            >
              clear
            </button>
          </p>
        ) : null}
      </div>

      <ExpenseList filters={listFilters} showGroup />
    </div>
  )
}

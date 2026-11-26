import { Plus, Search, X } from "lucide-react"
import { useMemo, useState } from "react"
import {
  CATEGORIES,
  CATEGORY_SECTION_LABELS,
  type CategorySection,
} from "~/components/category-icon"
import { ExpenseList, type ListExpensesParams } from "~/components/expense-list"
import { Button } from "~/components/ui/button"
import {
  InputGroup,
  InputGroupAddon,
  InputGroupButton,
  InputGroupInput,
} from "~/components/ui/input-group"
import {
  Select,
  SelectContent,
  SelectGroup,
  SelectItem,
  SelectLabel,
  SelectTrigger,
  SelectValue,
} from "~/components/ui/select"

import { useDebouncedValue } from "./use-debounced-value"

export type GroupExpensesTabProps = {
  groupId: string
  onAddExpense: () => void
}

const SECTION_ORDER: readonly CategorySection[] = [
  "food",
  "home",
  "transport",
  "travel",
  "life",
  "entertainment",
  "other",
]

const categoryGroups = SECTION_ORDER.map((section) => ({
  categories: CATEGORIES.filter((category) => category.section === section),
  label: CATEGORY_SECTION_LABELS[section],
  section,
}))

const categoryItems: Record<string, string> = {
  all: "All categories",
  ...Object.fromEntries(
    CATEGORIES.map((category) => [category.id, category.label])
  ),
}

export function GroupExpensesTab({
  groupId,
  onAddExpense,
}: GroupExpensesTabProps) {
  const [search, setSearch] = useState("")
  const [category, setCategory] = useState("all")
  const debouncedSearch = useDebouncedValue(search.trim(), 250)
  const hasFilters = debouncedSearch.length > 0 || category !== "all"

  const filters = useMemo<ListExpensesParams>(
    () => ({
      group_id: groupId,
      ...(debouncedSearch ? { q: debouncedSearch } : {}),
      ...(category !== "all" ? { category } : {}),
    }),
    [category, debouncedSearch, groupId]
  )

  return (
    <div>
      <div className="flex flex-col gap-2 sm:flex-row sm:items-center">
        <InputGroup className="sm:max-w-sm">
          <InputGroupAddon>
            <Search />
          </InputGroupAddon>
          <InputGroupInput
            aria-label="Search this group's expenses"
            onChange={(event) => setSearch(event.target.value)}
            placeholder="Search expenses"
            value={search}
          />
          {search.length > 0 ? (
            <InputGroupAddon align="inline-end">
              <InputGroupButton
                aria-label="Clear search"
                onClick={() => setSearch("")}
                size="icon-xs"
                variant="ghost"
              >
                <X />
              </InputGroupButton>
            </InputGroupAddon>
          ) : null}
        </InputGroup>

        <Select
          items={categoryItems}
          onValueChange={(value) => setCategory(String(value))}
          value={category}
        >
          <SelectTrigger aria-label="Filter by category" className="sm:w-52">
            <SelectValue />
          </SelectTrigger>
          <SelectContent>
            <SelectItem value="all">All categories</SelectItem>
            {categoryGroups.map((group) => (
              <SelectGroup key={group.section}>
                <SelectLabel>{group.label}</SelectLabel>
                {group.categories.map((entry) => (
                  <SelectItem key={entry.id} value={entry.id}>
                    <entry.icon />
                    {entry.label}
                  </SelectItem>
                ))}
              </SelectGroup>
            ))}
          </SelectContent>
        </Select>

        {hasFilters ? (
          <Button
            className="text-muted-foreground sm:ml-auto"
            onClick={() => {
              setSearch("")
              setCategory("all")
            }}
            size="sm"
            variant="ghost"
          >
            Clear filters
          </Button>
        ) : null}
      </div>

      <div className="mt-4">
        <ExpenseList
          emptyAction={
            hasFilters ? (
              <Button
                onClick={() => {
                  setSearch("")
                  setCategory("all")
                }}
                variant="outline"
              >
                Clear filters
              </Button>
            ) : (
              <Button onClick={onAddExpense}>
                <Plus />
                Add the first expense
              </Button>
            )
          }
          filters={filters}
        />
      </div>
    </div>
  )
}

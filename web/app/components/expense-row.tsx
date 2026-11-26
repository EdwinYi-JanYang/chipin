import { useQueryClient } from "@tanstack/react-query"
import { HandCoins, Repeat, RotateCcw } from "lucide-react"
import type { ReactNode } from "react"
import { Link, useLocation } from "react-router"
import { toast } from "sonner"

import { CategoryIcon } from "~/components/category-icon"
import { DateStub } from "~/components/date-stub"
import { Money } from "~/components/money"
import { Button } from "~/components/ui/button"
import { usePostV1ExpensesByExpenseIdRestore } from "~/generated/api/client"
import type { Expense } from "~/generated/api/model"
import { formatMoney } from "~/lib/money"
import { displayName, midSentenceName } from "~/lib/person-name"
import { cn } from "~/lib/utils"

export type ExpenseRowProps = {
  expense: Expense
  meId: string
  showGroup?: boolean
}

const dateLabel = (value: string) => {
  const match = /^(\d{4})-(\d{2})-(\d{2})$/.exec(value)
  if (!match) {
    return value
  }

  const date = new Date(
    Number(match[1]),
    Number(match[2]) - 1,
    Number(match[3])
  )
  return new Intl.DateTimeFormat("en-US", {
    day: "numeric",
    month: "short",
  }).format(date)
}

const payerNames = (expense: Expense, meId: string) => {
  const payers = expense.payers ?? []
  if (payers.length === 0) {
    return "Nobody"
  }

  const names = payers.map((payer) => displayName(payer.person, meId))
  if (names.length <= 2) {
    return names.join(" and ")
  }

  return `${names[0]} and ${names.length - 1} others`
}

export const expenseEffect = (amountMinor: number) => {
  if (amountMinor > 0) {
    return { label: "you lent", tone: "owed" as const }
  }
  if (amountMinor < 0) {
    return { label: "you borrowed", tone: "owe" as const }
  }

  return { label: "not involved", tone: "muted" as const }
}

function RestoreExpense({ expenseId }: { expenseId: string }) {
  const queryClient = useQueryClient()
  const restore = usePostV1ExpensesByExpenseIdRestore()

  return (
    <Button
      disabled={restore.isPending}
      onClick={() => {
        restore.mutate(
          { expenseId },
          {
            onError: (error) => {
              toast.error(
                error instanceof Error && error.message !== ""
                  ? error.message
                  : "ChipIn couldn't restore that expense."
              )
            },
            onSuccess: async () => {
              await queryClient.invalidateQueries()
              toast.success("Expense restored")
            },
          }
        )
      }}
      size="xs"
      variant="outline"
    >
      <RotateCcw />
      Restore
    </Button>
  )
}

const rowClassName =
  "flex min-w-0 flex-1 items-center gap-3 rounded-lg px-2 py-2.5 transition-colors hover:bg-muted/60"

export function ExpenseRow({
  expense,
  meId,
  showGroup = false,
}: ExpenseRowProps) {
  const location = useLocation()
  const params = new URLSearchParams(location.search)
  params.set("expense", expense.id)
  const href = `${location.pathname}?${params.toString()}`
  const deleted = expense.deleted_at !== null

  if (expense.kind === "payment") {
    const [from, to] = expense.payers ?? []
    const receiver = expense.shares?.[0]

    return (
      <RowFrame deleted={deleted} expenseId={expense.id} href={href}>
        <span className="flex size-7 shrink-0 items-center justify-center rounded-[9px] bg-tint-other text-tint-other-ink">
          <HandCoins className="size-3.5" />
        </span>
        <span className="min-w-0 flex-1 truncate text-muted-foreground text-sm">
          <span className="font-medium text-foreground">
            {displayName(from?.person, meId)}
          </span>{" "}
          paid{" "}
          <span className="font-medium text-foreground">
            {midSentenceName(receiver?.person ?? to?.person, meId)}
          </span>
          {showGroup && expense.group_name ? (
            <span className="text-muted-foreground">
              {" "}
              · {expense.group_name}
            </span>
          ) : null}
        </span>
        <span className="shrink-0 text-muted-foreground text-xs">
          {dateLabel(expense.date)}
        </span>
        {deleted ? null : (
          <Money
            amountMinor={expense.total_minor}
            className="shrink-0 text-sm"
            currency={expense.currency}
            tone="auto"
          />
        )}
      </RowFrame>
    )
  }

  const effect = expenseEffect(expense.my_effect_minor)

  return (
    <RowFrame deleted={deleted} expenseId={expense.id} href={href}>
      <DateStub date={expense.date} />
      <CategoryIcon category={expense.category} />
      <span className="min-w-0 flex-1">
        <span
          className={cn(
            "flex items-center gap-1.5 truncate font-medium text-sm",
            deleted && "text-muted-foreground line-through"
          )}
        >
          {expense.description}
          {expense.repeat && expense.repeat !== "none" ? (
            <Repeat
              aria-label={`repeats ${expense.repeat}`}
              className="size-3 text-muted-foreground"
            />
          ) : null}
        </span>
        <span className="block truncate text-muted-foreground text-xs">
          {payerNames(expense, meId)} paid{" "}
          {formatMoney(expense.total_minor, expense.currency)}
          {showGroup && expense.group_name ? ` · ${expense.group_name}` : ""}
        </span>
      </span>
      {deleted ? null : (
        <span
          className={cn(
            "shrink-0 text-right text-xs",
            effect.tone === "owed" && "text-owed",
            effect.tone === "owe" && "text-owe",
            effect.tone === "muted" && "text-muted-foreground"
          )}
        >
          <span className="block">{effect.label}</span>
          {effect.tone !== "muted" ? (
            <Money
              amountMinor={Math.abs(expense.my_effect_minor)}
              className="font-medium text-sm"
              currency={expense.currency}
              tone={effect.tone}
            />
          ) : null}
        </span>
      )}
    </RowFrame>
  )
}

function RowFrame({
  children,
  deleted,
  expenseId,
  href,
}: {
  children: ReactNode
  deleted: boolean
  expenseId: string
  href: string
}) {
  if (!deleted) {
    return (
      <Link className={rowClassName} to={href}>
        {children}
      </Link>
    )
  }

  return (
    <div className="flex items-center gap-2">
      <Link className={rowClassName} to={href}>
        {children}
      </Link>
      <span className="shrink-0 font-mono text-[10px] text-muted-foreground uppercase tracking-[0.12em]">
        deleted
      </span>
      <RestoreExpense expenseId={expenseId} />
    </div>
  )
}

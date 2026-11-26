import {
  ArrowUpRight,
  CheckCircle2,
  ChevronDown,
  HandCoins,
} from "lucide-react"
import { Link } from "react-router"

import { Money, type MoneyTone } from "~/components/money"
import { PersonAvatar } from "~/components/person-avatar"
import { Button } from "~/components/ui/button"
import { useExpenseEditor } from "~/features/expense-editor/editor-context"
import type {
  ShellData,
  ShellFriend,
  ShellGroup,
} from "~/features/shell/shell-data"
import { formatMoney } from "~/lib/money"
import { cn } from "~/lib/utils"

import {
  dashboardFigures,
  groupForBalance,
  peopleByBalance,
  settlementSuggestions,
} from "./dashboard"

function Figure({
  amountMinor,
  className,
  currency,
  label,
  net = false,
  tone,
}: {
  amountMinor: number
  className?: string
  currency: string
  label: string
  net?: boolean
  tone: MoneyTone
}) {
  return (
    <div className={cn("px-3 py-4 sm:px-5 sm:py-5", className)}>
      <dt className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.14em]">
        {label}
      </dt>
      <dd className="mt-1.5">
        <Money
          amountMinor={amountMinor}
          className={cn(
            "font-medium text-xl tracking-tight sm:text-2xl",
            net && "font-semibold"
          )}
          currency={currency}
          signDisplay={net ? "exceptZero" : "auto"}
          tone={tone}
        />
      </dd>
    </div>
  )
}

function SuggestionRow({
  group,
  onRecordPayment,
  suggestion,
}: {
  group: ShellGroup | null
  onRecordPayment: () => void
  suggestion: ReturnType<typeof settlementSuggestions>[number]
}) {
  const { amountMinor, currency, direction, friend } = suggestion

  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2.5 sm:py-3">
      <PersonAvatar
        id={friend.id}
        isPlaceholder={friend.isPlaceholder}
        name={friend.name}
        size="md"
      />
      <p className="min-w-0 flex-1 text-sm">
        {direction === "owe" ? (
          <>
            <span className="text-muted-foreground">You owe</span>{" "}
            <span className="font-medium">{friend.name}</span>{" "}
          </>
        ) : (
          <>
            <span className="font-medium">{friend.name}</span>{" "}
            <span className="text-muted-foreground">owes you</span>{" "}
          </>
        )}
        <Money
          amountMinor={amountMinor}
          currency={currency}
          tone={direction === "owe" ? "owe" : "owed"}
        />
        <span className="text-muted-foreground">
          {group ? ` · ${group.name}` : ""}
        </span>
      </p>
      <Button
        aria-label="Record payment"
        className="ml-auto shrink-0"
        onClick={onRecordPayment}
        size="sm"
        variant="outline"
      >
        <span className="sm:hidden">Record</span>
        <span className="hidden sm:inline">Record payment</span>
        <ArrowUpRight />
      </Button>
    </li>
  )
}

function PeopleCard({
  groups,
  people,
  title,
  tone,
}: {
  groups: readonly ShellGroup[]
  people: readonly ShellFriend[]
  title: string
  tone: Extract<MoneyTone, "owe" | "owed">
}) {
  const total = people.reduce(
    (sum, person) => sum + Math.abs(person.balance?.amountMinor ?? 0),
    0
  )
  const currency = people[0]?.balance?.currency ?? "USD"

  return (
    <section className="overflow-hidden rounded-[10px] border border-border bg-card">
      <header className="flex items-end justify-between gap-3 border-border border-b border-dashed px-4 py-3 sm:py-3.5">
        <div>
          <h2 className="font-heading font-semibold text-lg tracking-tight">
            {title}
          </h2>
          <p className="text-muted-foreground text-xs">
            {people.length === 0
              ? "Nobody right now"
              : people.length + (people.length === 1 ? " person" : " people")}
          </p>
        </div>
        {people.length > 0 && (
          <Money
            amountMinor={total}
            className="font-semibold text-lg"
            currency={currency}
            tone={tone}
          />
        )}
      </header>
      {people.length === 0 ? (
        <p className="px-4 py-10 text-center text-muted-foreground text-sm">
          {title === "Owes you"
            ? "Nothing outstanding. Nice."
            : "You are all paid up."}
        </p>
      ) : (
        <ul className="space-y-0.5 p-1.5">
          {people.map((person) => {
            const balance = person.balance
            if (!balance) {
              return null
            }

            const group = groupForBalance(balance, groups)

            return (
              <li key={person.id}>
                <Link
                  className="flex items-center gap-3 rounded-lg px-2.5 py-2 transition-colors hover:bg-muted/60 sm:py-2.5"
                  to={`/app/friends/${person.id}`}
                >
                  <PersonAvatar
                    id={person.id}
                    isPlaceholder={person.isPlaceholder}
                    name={person.name}
                  />
                  <span className="min-w-0 flex-1">
                    <span className="block truncate font-medium text-sm">
                      {person.name}
                    </span>
                    <span className="block truncate text-muted-foreground text-xs">
                      {group?.name ?? "Direct"}
                    </span>
                  </span>
                  <Money
                    amountMinor={Math.abs(balance.amountMinor)}
                    className="font-medium text-sm"
                    currency={balance.currency}
                    tone={tone}
                  />
                </Link>
              </li>
            )
          })}
        </ul>
      )}
    </section>
  )
}

function SettledPeople({
  groups,
  people,
}: {
  groups: readonly ShellGroup[]
  people: readonly ShellFriend[]
}) {
  if (people.length === 0) {
    return null
  }

  return (
    <details className="group mt-4 rounded-[10px] border border-border border-dashed bg-card/60">
      <summary className="flex cursor-pointer list-none items-center gap-2 px-4 py-3 text-sm [&::-webkit-details-marker]:hidden">
        <CheckCircle2 className="size-4 text-muted-foreground" />
        <span className="text-muted-foreground">Settled up</span>
        <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-muted px-1.5 font-medium text-[11px] text-muted-foreground">
          {people.length}
        </span>
        <ChevronDown className="ml-auto size-4 text-muted-foreground transition-transform group-open:rotate-180" />
      </summary>
      <div className="grid gap-1 border-border border-t border-dashed p-2 sm:grid-cols-2">
        {people.map((person) => {
          const group = groupForBalance(person.balance, groups)

          return (
            <Link
              className="flex items-center gap-2.5 rounded-lg px-2 py-2 transition-colors hover:bg-muted/60"
              key={person.id}
              to={`/app/friends/${person.id}`}
            >
              <PersonAvatar
                id={person.id}
                isPlaceholder={person.isPlaceholder}
                name={person.name}
                size="sm"
              />
              <span className="min-w-0 flex-1 truncate text-sm">
                {person.name}
              </span>
              <span className="truncate text-muted-foreground text-xs">
                {group?.name ?? "settled up"}
              </span>
            </Link>
          )
        })}
      </div>
    </details>
  )
}

export function Dashboard({ shell }: { shell: ShellData }) {
  const { openExpenseEditor } = useExpenseEditor()
  const figures = dashboardFigures(shell.groups, shell.me.defaultCurrency)
  const suggestions = settlementSuggestions(shell.friends, shell.groups)
  const people = peopleByBalance(shell.friends)

  const recordPayment = (
    friend: ShellFriend,
    amountMinor: number,
    currency: string,
    group: ShellGroup | null
  ) => {
    openExpenseEditor({
      contextLabel: `${friend.name} · ${formatMoney(amountMinor, currency)}`,
      groupId: group?.id,
      mode: "payment",
      personId: friend.id,
    })
  }

  return (
    <div className="py-5 lg:py-8">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="font-medium text-[10px] text-primary uppercase tracking-[0.18em]">
            Overview
          </p>
          <h1 className="mt-1 font-heading font-semibold text-4xl tracking-tight">
            Dashboard
          </h1>
        </div>
        <p className="text-muted-foreground text-xs">
          Amounts in {figures.currency}
          {figures.mixedCurrencies ? " · mixed currencies are approximate" : ""}
        </p>
      </header>

      <dl className="mt-5 grid grid-cols-3 overflow-hidden rounded-[10px] border border-border bg-card lg:mt-6">
        <Figure
          amountMinor={figures.owedMinor}
          currency={figures.currency}
          label="You are owed"
          tone="owed"
        />
        <Figure
          amountMinor={figures.oweMinor}
          className="border-border border-l border-dashed"
          currency={figures.currency}
          label="You owe"
          tone="owe"
        />
        <Figure
          amountMinor={figures.netMinor}
          className="border-border border-l border-dashed bg-muted/30"
          currency={figures.currency}
          label="Net"
          net
          tone="auto"
        />
      </dl>

      {suggestions.length > 0 && (
        <section
          aria-label="Settle up suggestions"
          className="mt-3 overflow-hidden rounded-[10px] border border-border bg-card lg:mt-4"
        >
          <header className="flex items-center gap-2.5 border-border border-b border-dashed px-4 py-3">
            <span className="flex size-7 items-center justify-center rounded-full bg-primary/10 text-primary">
              <HandCoins className="size-4" />
            </span>
            <h2 className="font-heading font-semibold text-base tracking-tight">
              Settle up
            </h2>
            <span className="ml-auto text-muted-foreground text-xs">
              {suggestions.length} suggested
            </span>
          </header>
          <ul className="divide-y divide-dashed divide-border">
            {suggestions.map((suggestion) => (
              <SuggestionRow
                group={suggestion.group}
                key={suggestion.friend.id}
                onRecordPayment={() =>
                  recordPayment(
                    suggestion.friend,
                    suggestion.amountMinor,
                    suggestion.currency,
                    suggestion.group
                  )
                }
                suggestion={suggestion}
              />
            ))}
          </ul>
        </section>
      )}

      <div className="mt-3 grid gap-4 lg:mt-4 lg:grid-cols-2">
        <PeopleCard
          groups={shell.groups}
          people={people.owesYou}
          title="Owes you"
          tone="owed"
        />
        <PeopleCard
          groups={shell.groups}
          people={people.youOwe}
          title="You owe"
          tone="owe"
        />
      </div>

      <SettledPeople groups={shell.groups} people={people.settled} />
    </div>
  )
}

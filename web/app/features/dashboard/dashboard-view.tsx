import {
  ArrowUpRight,
  CheckCircle2,
  ChevronDown,
  HandCoins,
  Plus,
  UserPlus,
  UsersRound,
} from "lucide-react"
import { useState } from "react"
import { Link } from "react-router"
import { Money, type MoneyTone } from "~/components/money"
import { PersonAvatar } from "~/components/person-avatar"
import { Button } from "~/components/ui/button"
import {
  Popover,
  PopoverContent,
  PopoverDescription,
  PopoverTitle,
  PopoverTrigger,
} from "~/components/ui/popover"
import { Skeleton } from "~/components/ui/skeleton"
import { useExpenseEditor } from "~/features/expense-editor/editor-context"
import { CreateGroupDialog } from "~/features/groups/create-group-dialog"
import { AddFriendDialog } from "~/features/people/add-friend-dialog"
import { useSettleUp } from "~/features/settle-up/settle-up-context"
import type { ShellData } from "~/features/shell/shell-data"
import { useGetV1Balances, useGetV1SettleUp } from "~/generated/api/client"
import { successData } from "~/lib/api-response"
import { formatMoney } from "~/lib/money"
import { pluralize } from "~/lib/plural"
import { cn } from "~/lib/utils"

import {
  type CardFigure,
  cardFigure,
  cardTotals,
  type DashboardPerson,
  type DashboardSuggestion,
  dashboardFigures,
  dashboardPeople,
  dashboardSuggestions,
} from "./dashboard"

const figureTones: Record<"net" | "owe" | "owed", MoneyTone> = {
  net: "auto",
  owe: "owe",
  owed: "owed",
}

type FigureRow = {
  currency: string
  value: number
}

function CurrencyRows({
  emptyLabel,
  rows,
  tone,
}: {
  emptyLabel: string
  rows: FigureRow[]
  tone: MoneyTone
}) {
  if (rows.length === 0) {
    return <p className="text-muted-foreground text-sm">{emptyLabel}</p>
  }

  return (
    <ul className="space-y-2">
      {rows.map((row) => (
        <li
          className="flex items-baseline justify-between gap-3"
          key={row.currency}
        >
          <span className="font-medium text-muted-foreground text-xs tracking-[0.08em]">
            {row.currency}
          </span>
          <Money
            amountMinor={row.value}
            className="font-medium"
            currency={row.currency}
            tone={row.value === 0 ? "muted" : tone}
          />
        </li>
      ))}
    </ul>
  )
}

function FigureCell({
  approximate,
  className,
  label,
  rows,
  signDisplay,
  tone,
  value,
}: {
  approximate: boolean
  className?: string
  label: string
  rows: FigureRow[]
  signDisplay: Intl.NumberFormatOptions["signDisplay"]
  tone: MoneyTone
  value: FigureRow
}) {
  return (
    <Popover>
      <PopoverTrigger
        render={
          <button
            className={cn(
              "flex w-full items-baseline justify-between gap-2 px-4 py-3 text-left transition-colors hover:bg-muted/40 sm:block sm:px-5 sm:py-5",
              className
            )}
            type="button"
          />
        }
      >
        <span className="block font-medium text-[10px] text-muted-foreground uppercase tracking-[0.14em]">
          {label}
        </span>
        <span className="flex items-baseline gap-1.5 sm:mt-1.5">
          {approximate && (
            <span className="text-muted-foreground text-sm">≈</span>
          )}
          <Money
            amountMinor={value.value}
            className="font-medium text-lg tracking-tight sm:text-2xl"
            currency={value.currency}
            signDisplay={signDisplay}
            tone={tone}
          />
        </span>
      </PopoverTrigger>
      <PopoverContent align="start">
        <PopoverTitle>{label}</PopoverTitle>
        <PopoverDescription>
          {rows.length === 1
            ? "Everything is in one currency."
            : "Converted to your default currency."}
        </PopoverDescription>
        <CurrencyRows
          emptyLabel="Nothing outstanding."
          rows={rows}
          tone={tone}
        />
      </PopoverContent>
    </Popover>
  )
}

function Figures({ shell }: { shell: ShellData }) {
  const balancesQuery = useGetV1Balances()
  const balances = successData(balancesQuery.data?.data)
  const figures = dashboardFigures(balances, shell.me.defaultCurrency)
  const converted = figures.converted

  if (!balances) {
    return (
      <div className="mt-5 grid grid-cols-3 overflow-hidden rounded-[10px] border border-border bg-card">
        {["You are owed", "You owe", "Net"].map((label) => (
          <div className="px-3 py-4 sm:px-5 sm:py-5" key={label}>
            <Skeleton className="h-2.5 w-20" />
            <Skeleton className="mt-2 h-7 w-24" />
          </div>
        ))}
      </div>
    )
  }

  if (!converted) {
    return (
      <section className="mt-5 overflow-hidden rounded-[10px] border border-border bg-card">
        <header className="border-border border-b border-dashed px-4 py-3">
          <p className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.14em]">
            Balances by currency
          </p>
          <p className="mt-1 text-muted-foreground text-xs">
            Exchange rates are unavailable, so each currency stays on its own
            line.
          </p>
        </header>
        {figures.rows.length === 0 ? (
          <p className="px-4 py-6 text-muted-foreground text-sm">
            No balances yet.
          </p>
        ) : (
          <ul className="divide-y divide-dashed divide-border">
            {figures.rows.map((row) => (
              <li className="px-4 py-3" key={row.currency}>
                <p className="font-medium text-[10px] text-muted-foreground tracking-[0.14em]">
                  {row.currency}
                </p>
                <dl className="mt-2 grid grid-cols-3 gap-2">
                  <div>
                    <dt className="text-[10px] text-muted-foreground uppercase tracking-[0.1em]">
                      Owed
                    </dt>
                    <dd>
                      <Money
                        amountMinor={row.owedMinor}
                        currency={row.currency}
                        tone="owed"
                      />
                    </dd>
                  </div>
                  <div>
                    <dt className="text-[10px] text-muted-foreground uppercase tracking-[0.1em]">
                      Owe
                    </dt>
                    <dd>
                      <Money
                        amountMinor={row.oweMinor}
                        currency={row.currency}
                        tone="owe"
                      />
                    </dd>
                  </div>
                  <div>
                    <dt className="text-[10px] text-muted-foreground uppercase tracking-[0.1em]">
                      Net
                    </dt>
                    <dd>
                      <Money
                        amountMinor={row.netMinor}
                        currency={row.currency}
                        signDisplay="exceptZero"
                      />
                    </dd>
                  </div>
                </dl>
              </li>
            ))}
          </ul>
        )}
      </section>
    )
  }

  const approximate = (amountMinor: number) =>
    figures.mixedCurrencies && amountMinor !== 0

  const owedRows = figures.rows.map((row) => ({
    currency: row.currency,
    value: row.owedMinor,
  }))
  const oweRows = figures.rows.map((row) => ({
    currency: row.currency,
    value: row.oweMinor,
  }))
  const netRows = figures.rows.map((row) => ({
    currency: row.currency,
    value: row.netMinor,
  }))

  return (
    <>
      <div className="mt-5 grid grid-cols-1 overflow-hidden rounded-[10px] border border-border bg-card sm:grid-cols-3 lg:mt-6">
        <FigureCell
          approximate={approximate(converted.owedMinor)}
          label="You are owed"
          rows={owedRows}
          signDisplay="auto"
          tone={converted.owedMinor === 0 ? "muted" : figureTones.owed}
          value={{ currency: converted.currency, value: converted.owedMinor }}
        />
        <FigureCell
          approximate={approximate(converted.oweMinor)}
          className="border-border border-t border-dashed sm:border-t-0 sm:border-l"
          label="You owe"
          rows={oweRows}
          signDisplay="auto"
          tone={converted.oweMinor === 0 ? "muted" : figureTones.owe}
          value={{ currency: converted.currency, value: converted.oweMinor }}
        />
        <FigureCell
          approximate={approximate(converted.netMinor)}
          className="border-border border-t border-dashed bg-muted/30 sm:border-t-0 sm:border-l"
          label="Net"
          rows={netRows}
          signDisplay="exceptZero"
          tone={figureTones.net}
          value={{ currency: converted.currency, value: converted.netMinor }}
        />
      </div>
      <p className="mt-2 text-muted-foreground text-xs">
        Amounts in {figures.defaultCurrency}
        {figures.mixedCurrencies ? " · mixed currencies are approximate" : ""}
        {figures.ratesDate ? ` · rates from ${figures.ratesDate}` : ""}
      </p>
    </>
  )
}

function SuggestionRow({
  onRecordPayment,
  suggestion,
}: {
  onRecordPayment: (suggestion: DashboardSuggestion) => void
  suggestion: DashboardSuggestion
}) {
  const { amountMinor, currency, direction, groupName, person } = suggestion

  return (
    <li className="flex flex-wrap items-center gap-x-3 gap-y-2 px-4 py-2.5 sm:py-3">
      <PersonAvatar
        id={person.id}
        isPlaceholder={person.is_placeholder}
        name={person.name}
        size="md"
      />
      <p className="min-w-0 flex-1 text-sm">
        {direction === "owe" ? (
          <>
            <span className="text-muted-foreground">You owe</span>{" "}
            <span className="font-medium">{person.name}</span>{" "}
          </>
        ) : (
          <>
            <span className="font-medium">{person.name}</span>{" "}
            <span className="text-muted-foreground">owes you</span>{" "}
          </>
        )}
        <Money
          amountMinor={amountMinor}
          currency={currency}
          tone={direction === "owe" ? "owe" : "owed"}
        />
        <span className="text-muted-foreground">
          {groupName ? ` · ${groupName}` : " · Direct"}
        </span>
      </p>
      <Button
        aria-label={`Record payment ${direction === "owe" ? "to" : "from"} ${person.name}`}
        className="ml-auto shrink-0"
        onClick={() => onRecordPayment(suggestion)}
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

function SettleUpStrip({ shell }: { shell: ShellData }) {
  const settleUpQuery = useGetV1SettleUp()
  const suggestions = dashboardSuggestions(
    successData(settleUpQuery.data?.data)?.suggestions,
    shell.groups,
    shell.me.id
  )
  const { open } = useSettleUp()

  if (suggestions.length === 0) {
    return null
  }

  return (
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
            key={`${suggestion.person.id}-${suggestion.groupId ?? "direct"}-${suggestion.currency}`}
            onRecordPayment={(next) =>
              open({
                groupId: next.groupId ?? undefined,
                personId: next.person.id,
              })
            }
            suggestion={suggestion}
          />
        ))}
      </ul>
    </section>
  )
}

function CardHeaderTotals({
  figure,
  people,
  tone,
}: {
  figure: CardFigure | null
  people: DashboardPerson[]
  tone: Extract<MoneyTone, "owe" | "owed">
}) {
  const totals = cardTotals(people)
  if (!figure && totals.length === 0) {
    return null
  }

  const breakdown = totals.length > 0 && (figure === null || totals.length > 1)

  return (
    <span className="flex flex-col items-end gap-0.5">
      {figure && (
        <span className="flex items-baseline gap-1">
          {figure.approximate && (
            <span className="text-muted-foreground text-xs">≈</span>
          )}
          <Money
            amountMinor={figure.value}
            className="font-semibold text-base"
            currency={figure.currency}
            tone={tone}
          />
        </span>
      )}
      {breakdown && (
        <span className="font-mono text-[11px] text-muted-foreground tabular-nums">
          {totals
            .map((total) => formatMoney(total.amountMinor, total.currency))
            .join(" · ")}
        </span>
      )}
    </span>
  )
}

function PeopleCard({
  emptyCopy,
  figure,
  people,
  title,
  tone,
}: {
  emptyCopy: string
  figure: CardFigure | null
  people: DashboardPerson[]
  title: string
  tone: Extract<MoneyTone, "owe" | "owed">
}) {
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
              : pluralize(people.length, "person", "people")}
          </p>
        </div>
        {people.length > 0 && (
          <CardHeaderTotals figure={figure} people={people} tone={tone} />
        )}
      </header>
      {people.length === 0 ? (
        <p className="px-4 py-10 text-center text-muted-foreground text-sm">
          {emptyCopy}
        </p>
      ) : (
        <ul className="space-y-0.5 p-1.5">
          {people.map((person) => (
            <li key={person.person.id}>
              <Link
                className="flex items-center gap-3 rounded-lg px-2.5 py-2 transition-colors hover:bg-muted/60 sm:py-2.5"
                to={`/app/friends/${person.person.id}`}
              >
                <PersonAvatar
                  id={person.person.id}
                  isPlaceholder={person.person.is_placeholder}
                  name={person.person.name}
                />
                <span className="min-w-0 flex-1">
                  <span className="block truncate font-medium text-sm">
                    {person.person.name}
                  </span>
                  {person.groupNames.length > 0 ? (
                    <span className="block truncate text-muted-foreground text-xs">
                      {person.groupNames.join(" · ")}
                    </span>
                  ) : null}
                </span>
                <span className="flex shrink-0 flex-col items-end gap-0.5">
                  {person.balances.map((balance) => (
                    <Money
                      amountMinor={Math.abs(balance.amount_minor)}
                      className="font-medium text-xs"
                      currency={balance.currency}
                      key={balance.currency}
                      tone={tone}
                    />
                  ))}
                </span>
              </Link>
            </li>
          ))}
        </ul>
      )}
    </section>
  )
}

function SettledPeople({ people }: { people: DashboardPerson[] }) {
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
        {people.map((person) => (
          <Link
            className="flex items-center gap-2.5 rounded-lg px-2 py-2 transition-colors hover:bg-muted/60"
            key={person.person.id}
            to={`/app/friends/${person.person.id}`}
          >
            <PersonAvatar
              id={person.person.id}
              isPlaceholder={person.person.is_placeholder}
              name={person.person.name}
              size="sm"
            />
            <span className="min-w-0 flex-1 truncate text-sm">
              {person.person.name}
            </span>
            <span className="truncate text-muted-foreground text-xs">
              settled up
            </span>
          </Link>
        ))}
      </div>
    </details>
  )
}

function FirstRun({ defaultCurrency }: { defaultCurrency: string }) {
  const { open } = useExpenseEditor()
  const [addFriendOpen, setAddFriendOpen] = useState(false)
  const [createGroupOpen, setCreateGroupOpen] = useState(false)

  return (
    <>
      <section className="mt-6 overflow-hidden rounded-[10px] border border-border bg-card">
        <header className="border-border border-b border-dashed px-5 py-4">
          <h2 className="font-heading font-semibold text-xl tracking-tight">
            Start your ledger
          </h2>
          <p className="mt-1 text-muted-foreground text-sm">
            Three short steps and ChipIn will tell you who owes whom, always.
          </p>
        </header>
        <ol className="divide-y divide-dashed divide-border">
          <li className="flex flex-wrap items-center gap-3 px-5 py-4">
            <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary/10 font-medium text-primary text-sm">
              1
            </span>
            <span className="min-w-0 flex-1">
              <span className="block font-medium text-sm">Create a group</span>
              <span className="block text-muted-foreground text-xs">
                A home, a trip, a couple or anything else you share.
              </span>
            </span>
            <Button
              onClick={() => setCreateGroupOpen(true)}
              size="sm"
              variant="outline"
            >
              <UsersRound />
              Create a group
            </Button>
          </li>
          <li className="flex flex-wrap items-center gap-3 px-5 py-4">
            <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary/10 font-medium text-primary text-sm">
              2
            </span>
            <span className="min-w-0 flex-1">
              <span className="block font-medium text-sm">Add your people</span>
              <span className="block text-muted-foreground text-xs">
                Friends without an account can claim their history later.
              </span>
            </span>
            <Button
              onClick={() => setAddFriendOpen(true)}
              size="sm"
              variant="outline"
            >
              <UserPlus />
              Add a friend
            </Button>
          </li>
          <li className="flex flex-wrap items-center gap-3 px-5 py-4">
            <span className="flex size-8 shrink-0 items-center justify-center rounded-full bg-primary/10 font-medium text-primary text-sm">
              3
            </span>
            <span className="min-w-0 flex-1">
              <span className="block font-medium text-sm">
                Add the first expense
              </span>
              <span className="block text-muted-foreground text-xs">
                Dinner, rent, a taxi. ChipIn does the maths.
              </span>
            </span>
            <Button onClick={() => open()} size="sm">
              <Plus />
              Add an expense
            </Button>
          </li>
        </ol>
        <div className="border-border border-t border-dashed px-5 py-3">
          <Link
            className="text-primary text-sm underline underline-offset-4"
            to="/app/settings?tab=import"
          >
            Import from a Splitwise CSV
          </Link>
        </div>
      </section>
      <AddFriendDialog onOpenChange={setAddFriendOpen} open={addFriendOpen} />
      <CreateGroupDialog
        defaultCurrency={defaultCurrency}
        onOpenChange={setCreateGroupOpen}
        open={createGroupOpen}
      />
    </>
  )
}

export function Dashboard({ shell }: { shell: ShellData }) {
  const balancesQuery = useGetV1Balances()
  const settleUpQuery = useGetV1SettleUp()
  const balances = successData(balancesQuery.data?.data)
  const figures = dashboardFigures(balances, shell.me.defaultCurrency)
  const suggestionRows =
    successData(settleUpQuery.data?.data)?.suggestions ?? []
  const people = dashboardPeople(
    balances?.friends,
    suggestionRows,
    shell.groups,
    shell.me.id
  )
  const isFirstRun = shell.groups.length === 0 && shell.friends.length === 0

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
      </header>

      {isFirstRun ? (
        <FirstRun defaultCurrency={shell.me.defaultCurrency} />
      ) : (
        <>
          <Figures shell={shell} />
          <SettleUpStrip shell={shell} />
          <div className="mt-3 grid gap-4 lg:mt-4 lg:grid-cols-2">
            <PeopleCard
              emptyCopy="Nothing outstanding. Nice."
              figure={cardFigure(figures, "owed")}
              people={people.owesYou}
              title="Owes you"
              tone="owed"
            />
            <PeopleCard
              emptyCopy="You are all paid up."
              figure={cardFigure(figures, "owe")}
              people={people.youOwe}
              title="You owe"
              tone="owe"
            />
          </div>
          <SettledPeople people={people.settled} />
        </>
      )}
    </div>
  )
}

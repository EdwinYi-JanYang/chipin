import { ChartPie, TrendingUp } from "lucide-react"
import { useMemo, useState } from "react"
import type { TooltipContentProps } from "recharts"
import {
  Bar,
  BarChart,
  CartesianGrid,
  Cell,
  Pie,
  PieChart,
  Tooltip as RechartsTooltip,
  ResponsiveContainer,
  XAxis,
  YAxis,
} from "recharts"

import { CategoryIcon, categoryDefinition } from "~/components/category-icon"
import { EmptyState } from "~/components/empty-state"
import { Money } from "~/components/money"
import { PersonAvatar } from "~/components/person-avatar"
import { Button } from "~/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "~/components/ui/card"
import { Skeleton } from "~/components/ui/skeleton"
import { ToggleGroup, ToggleGroupItem } from "~/components/ui/toggle-group"
import {
  useGetV1GroupsByGroupIdTotals,
  useGetV1Insights,
} from "~/generated/api/client"
import type { GroupTotalBody } from "~/generated/api/model"
import { minorExponent } from "~/lib/money"
import { cn } from "~/lib/utils"

import { percentOf, spentByCurrency } from "./group-balance"
import {
  rangeFilters,
  TOTALS_PRESETS,
  type TotalsPreset,
  totalsRange,
} from "./totals-range"

export type GroupTotalsTabProps = {
  groupId: string
  meId: string
}

const CHART_COLORS = [
  "var(--chart-1)",
  "var(--chart-2)",
  "var(--chart-3)",
  "var(--chart-4)",
  "var(--chart-5)",
  "var(--tint-food-ink)",
  "var(--tint-home-ink)",
  "var(--tint-transport-ink)",
  "var(--tint-travel-ink)",
  "var(--tint-life-ink)",
  "var(--tint-entertainment-ink)",
  "var(--tint-other-ink)",
]

const compactMoney = (amountMinor: number, currency: string) => {
  const exponent = minorExponent(currency)

  return new Intl.NumberFormat("en-US", {
    currency,
    currencyDisplay: "narrowSymbol",
    maximumFractionDigits: 1,
    notation: "compact",
    style: "currency",
  }).format(amountMinor / 10 ** exponent)
}

const monthLabel = (month: string) => {
  const match = /^(\d{4})-(\d{2})$/.exec(month)
  if (!match) {
    return month
  }

  return new Intl.DateTimeFormat("en-US", { month: "short" }).format(
    new Date(Number(match[1]), Number(match[2]) - 1, 1)
  )
}

function ChartTooltip({
  active,
  currency,
  labels,
  payload,
}: TooltipContentProps & {
  currency: string
  labels?: Record<string, string>
}) {
  if (!active || !payload || payload.length === 0) {
    return null
  }

  return (
    <div className="rounded-lg border border-border bg-popover px-3 py-2 text-xs shadow-[0_18px_45px_-24px_oklch(0.22_0.01_75/0.45)]">
      <div className="grid gap-1">
        {payload.map((entry) => {
          const value = typeof entry.value === "number" ? entry.value : null
          if (value === null) {
            return null
          }

          const key = String(entry.dataKey ?? entry.name ?? "")
          const name = labels?.[key] ?? String(entry.name ?? "")

          return (
            <div
              className="flex items-baseline justify-between gap-4"
              key={key}
            >
              <span className="text-muted-foreground">{name}</span>
              <Money
                amountMinor={value}
                className="font-medium"
                currency={currency}
              />
            </div>
          )
        })}
      </div>
    </div>
  )
}

function SpendBar({
  currency,
  label,
  max,
  tone,
  value,
}: {
  currency: string
  label: string
  max: number
  tone: "paid" | "share"
  value: number
}) {
  return (
    <div className="flex items-center gap-2">
      <span className="w-11 shrink-0 text-[10px] text-muted-foreground uppercase tracking-[0.1em]">
        {label}
      </span>
      <span className="h-1.5 flex-1 overflow-hidden rounded-full bg-muted">
        <span
          className={cn(
            "block h-full rounded-full",
            tone === "paid" ? "bg-[var(--chart-1)]" : "bg-[var(--chart-2)]"
          )}
          style={{ width: `${percentOf(value, max)}%` }}
        />
      </span>
      <Money
        amountMinor={value}
        className="w-20 shrink-0 text-right text-xs"
        currency={currency}
        tone="muted"
      />
    </div>
  )
}

function MemberSpendCard({
  meId,
  total,
}: {
  meId: string
  total: GroupTotalBody
}) {
  const members = [...(total.members ?? [])].sort(
    (left, right) => right.paid_minor - left.paid_minor
  )
  const max = Math.max(
    1,
    ...members.map((member) => Math.max(member.paid_minor, member.share_minor))
  )

  return (
    <div>
      <div className="mb-3 flex flex-wrap items-baseline justify-between gap-2">
        <p className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.16em]">
          Paid vs share · {total.currency}
        </p>
        <div className="flex items-center gap-3 text-[10px] text-muted-foreground">
          <span className="inline-flex items-center gap-1">
            <span className="size-1.5 rounded-full bg-[var(--chart-1)]" />
            paid
          </span>
          <span className="inline-flex items-center gap-1">
            <span className="size-1.5 rounded-full bg-[var(--chart-2)]" />
            share
          </span>
        </div>
      </div>
      <ul className="divide-y divide-dashed divide-border">
        {members.map((member) => (
          <li className="py-3" key={member.person.id}>
            <div className="flex items-center gap-2">
              <PersonAvatar
                id={member.person.id}
                isPlaceholder={member.person.is_placeholder}
                name={member.person.name}
                size="sm"
              />
              <span className="min-w-0 flex-1 truncate text-sm">
                {member.person.name}
                {member.person.id === meId ? (
                  <span className="text-muted-foreground"> (you)</span>
                ) : null}
              </span>
            </div>
            <div className="mt-2 grid gap-1.5 pl-8">
              <SpendBar
                currency={total.currency}
                label="paid"
                max={max}
                tone="paid"
                value={member.paid_minor}
              />
              <SpendBar
                currency={total.currency}
                label="share"
                max={max}
                tone="share"
                value={member.share_minor}
              />
            </div>
          </li>
        ))}
      </ul>
    </div>
  )
}

function TotalsSkeleton() {
  return (
    <div className="space-y-4">
      <div className="grid gap-3 sm:grid-cols-3">
        {["one", "two", "three"].map((key) => (
          <div
            className="rounded-[10px] border border-border bg-card p-4"
            key={key}
          >
            <Skeleton className="h-3 w-24" />
            <Skeleton className="mt-3 h-7 w-32" />
          </div>
        ))}
      </div>
      <div className="grid gap-4 lg:grid-cols-2">
        <div className="rounded-[10px] border border-border bg-card p-4">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="mt-4 h-52 w-full" />
        </div>
        <div className="rounded-[10px] border border-border bg-card p-4">
          <Skeleton className="h-4 w-32" />
          <Skeleton className="mt-4 h-52 w-full" />
        </div>
      </div>
    </div>
  )
}

export function GroupTotalsTab({ groupId, meId }: GroupTotalsTabProps) {
  const [preset, setPreset] = useState<TotalsPreset>("this-month")
  const range = useMemo(
    () => rangeFilters(totalsRange(preset, new Date())),
    [preset]
  )

  const insightsQuery = useGetV1Insights({ group_id: groupId, ...range })
  const totalsQuery = useGetV1GroupsByGroupIdTotals(groupId, range)

  const insights =
    insightsQuery.data?.status === 200 ? insightsQuery.data.data : null
  const totals =
    totalsQuery.data?.status === 200 ? (totalsQuery.data.data.totals ?? []) : []
  const isLoading = insightsQuery.isLoading || totalsQuery.isLoading

  const currency = insights?.currency ?? "USD"
  const spent = spentByCurrency(totals)
  const hasSpend = spent.some((total) => total.amountMinor > 0)

  const categoryData = (insights?.by_category ?? [])
    .filter((entry) => entry.amount_minor > 0)
    .sort((left, right) => right.amount_minor - left.amount_minor)
    .map((entry, index) => ({
      amountMinor: entry.amount_minor,
      category: entry.category,
      color: CHART_COLORS[index % CHART_COLORS.length],
      label: categoryDefinition(entry.category).label,
      percent: percentOf(entry.amount_minor, insights?.my_share_minor ?? 0),
    }))

  const monthData = (insights?.by_month ?? []).map((entry) => ({
    label: monthLabel(entry.month),
    month: entry.month,
    my_share_minor: entry.my_share_minor,
    paid_minor: entry.paid_minor,
  }))

  return (
    <div>
      <div className="flex flex-wrap items-center justify-between gap-3">
        <p className="text-muted-foreground text-sm">
          Totals for the group, with your own share highlighted.
        </p>
        <ToggleGroup
          className="grid w-full grid-cols-2 gap-1 sm:w-fit sm:grid-cols-4"
          onValueChange={(value) => {
            const next = value[0]
            if (next) {
              setPreset(next as TotalsPreset)
            }
          }}
          value={[preset]}
        >
          {TOTALS_PRESETS.map((entry) => (
            <ToggleGroupItem
              className="px-2.5 text-xs"
              key={entry.id}
              value={entry.id}
            >
              {entry.label}
            </ToggleGroupItem>
          ))}
        </ToggleGroup>
      </div>

      <div className="mt-4">
        {isLoading ? (
          <TotalsSkeleton />
        ) : !hasSpend && categoryData.length === 0 ? (
          <EmptyState
            action={
              preset === "all-time" ? undefined : (
                <Button onClick={() => setPreset("all-time")} variant="outline">
                  Show all time
                </Button>
              )
            }
            description="Once this group adds expenses, the totals, categories and months show up here."
            icon={ChartPie}
            title="No spending in this range"
          />
        ) : (
          <div className="space-y-4">
            <dl className="grid gap-3 sm:grid-cols-[repeat(auto-fit,minmax(200px,1fr))]">
              {spent.map((total) => (
                <div
                  className="rounded-[10px] border border-border bg-card p-4"
                  key={total.currency}
                >
                  <dt className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.16em]">
                    Total spent · {total.currency}
                  </dt>
                  <dd>
                    <Money
                      amountMinor={total.amountMinor}
                      className="mt-2 block font-heading font-semibold text-2xl"
                      currency={total.currency}
                    />
                  </dd>
                </div>
              ))}
              <div className="rounded-[10px] border border-border bg-card p-4">
                <dt className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.16em]">
                  Your share
                  {insights?.approximate ? " (≈)" : ""}
                </dt>
                <dd>
                  <Money
                    amountMinor={insights?.my_share_minor ?? 0}
                    className="mt-2 block font-heading font-semibold text-2xl"
                    currency={currency}
                  />
                </dd>
              </div>
            </dl>

            <div className="grid gap-4 lg:grid-cols-2">
              <Card className="gap-3 py-5">
                <CardHeader>
                  <CardTitle>Your share by category</CardTitle>
                  <CardDescription>
                    Where your part of the spending went
                    {insights?.approximate
                      ? ", converted to your default currency"
                      : ""}
                    .
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  {categoryData.length === 0 ? (
                    <p className="text-muted-foreground text-sm">
                      No expenses in this range involve you.
                    </p>
                  ) : (
                    <div className="grid gap-4 sm:grid-cols-[200px_minmax(0,1fr)] sm:items-center">
                      <div className="relative h-[200px]">
                        <ResponsiveContainer height="100%" width="100%">
                          <PieChart>
                            <Pie
                              data={categoryData}
                              dataKey="amountMinor"
                              innerRadius={54}
                              nameKey="label"
                              outerRadius={82}
                              paddingAngle={2}
                              stroke="var(--card)"
                              strokeWidth={2}
                            >
                              {categoryData.map((entry) => (
                                <Cell fill={entry.color} key={entry.category} />
                              ))}
                            </Pie>
                            <RechartsTooltip
                              content={(props) => (
                                <ChartTooltip {...props} currency={currency} />
                              )}
                            />
                          </PieChart>
                        </ResponsiveContainer>
                        <div className="pointer-events-none absolute inset-0 flex flex-col items-center justify-center">
                          <span className="text-[9px] text-muted-foreground uppercase tracking-[0.14em]">
                            your share
                          </span>
                          <Money
                            amountMinor={insights?.my_share_minor ?? 0}
                            className="font-heading font-semibold text-base"
                            currency={currency}
                          />
                        </div>
                      </div>
                      <ul className="grid gap-1.5">
                        {categoryData.map((entry) => (
                          <li
                            className="flex items-center gap-2"
                            key={entry.category}
                          >
                            <span
                              aria-hidden
                              className="size-2 shrink-0 rounded-full"
                              style={{ backgroundColor: entry.color }}
                            />
                            <CategoryIcon category={entry.category} size="sm" />
                            <span className="min-w-0 flex-1 truncate text-sm">
                              {entry.label}
                            </span>
                            <Money
                              amountMinor={entry.amountMinor}
                              className="text-sm"
                              currency={currency}
                            />
                            <span className="w-10 text-right text-muted-foreground text-xs tabular-nums">
                              {Math.round(entry.percent)}%
                            </span>
                          </li>
                        ))}
                      </ul>
                    </div>
                  )}
                </CardContent>
              </Card>

              <Card className="gap-3 py-5">
                <CardHeader>
                  <CardTitle>Your share by month</CardTitle>
                  <CardDescription>
                    What you paid and what you owed each month.
                  </CardDescription>
                </CardHeader>
                <CardContent>
                  {monthData.length === 0 ? (
                    <p className="text-muted-foreground text-sm">
                      No expenses in this range.
                    </p>
                  ) : (
                    <>
                      <div className="mb-2 flex items-center gap-3 text-[10px] text-muted-foreground">
                        <span className="inline-flex items-center gap-1">
                          <span className="size-1.5 rounded-full bg-[var(--chart-1)]" />
                          my share
                        </span>
                        <span className="inline-flex items-center gap-1">
                          <span className="size-1.5 rounded-full bg-[var(--chart-2)]" />
                          I paid
                        </span>
                      </div>
                      <div className="h-[200px]">
                        <ResponsiveContainer height="100%" width="100%">
                          <BarChart
                            accessibilityLayer
                            data={monthData}
                            margin={{ bottom: 4, left: 0, right: 4, top: 4 }}
                          >
                            <CartesianGrid
                              stroke="var(--border)"
                              strokeDasharray="4 4"
                              vertical={false}
                            />
                            <XAxis
                              axisLine={false}
                              dataKey="label"
                              tickLine={false}
                              tickMargin={8}
                            />
                            <YAxis
                              axisLine={false}
                              tickFormatter={(value) =>
                                compactMoney(Number(value), currency)
                              }
                              tickLine={false}
                              tickMargin={6}
                              width={56}
                            />
                            <RechartsTooltip
                              content={(props) => (
                                <ChartTooltip
                                  {...props}
                                  currency={currency}
                                  labels={{
                                    my_share_minor: "My share",
                                    paid_minor: "I paid",
                                  }}
                                />
                              )}
                            />
                            <Bar
                              dataKey="my_share_minor"
                              fill="var(--chart-1)"
                              name="My share"
                              radius={[4, 4, 0, 0]}
                            />
                            <Bar
                              dataKey="paid_minor"
                              fill="var(--chart-2)"
                              name="I paid"
                              radius={[4, 4, 0, 0]}
                            />
                          </BarChart>
                        </ResponsiveContainer>
                      </div>
                    </>
                  )}
                </CardContent>
              </Card>
            </div>

            <Card className="gap-3 py-5">
              <CardHeader>
                <div className="flex items-center gap-2">
                  <TrendingUp className="size-4 text-ink-accent" />
                  <CardTitle>Paid vs share</CardTitle>
                </div>
                <CardDescription>
                  Who fronted the money and who used it. Payments are excluded.
                </CardDescription>
              </CardHeader>
              <CardContent>
                {totals.length === 0 ? (
                  <p className="text-muted-foreground text-sm">
                    No expenses in this range.
                  </p>
                ) : (
                  <div className="grid gap-6 lg:grid-cols-2">
                    {totals.map((total) => (
                      <MemberSpendCard
                        key={total.currency}
                        meId={meId}
                        total={total}
                      />
                    ))}
                  </div>
                )}
              </CardContent>
            </Card>
          </div>
        )}
      </div>
    </div>
  )
}

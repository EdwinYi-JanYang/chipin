import { ChevronDown, RefreshCw, UsersRound } from "lucide-react"
import { useState } from "react"
import { Link, useNavigate } from "react-router"

import { AvatarStack } from "~/components/avatar-stack"
import { EmptyState } from "~/components/empty-state"
import { Money } from "~/components/money"
import { Button } from "~/components/ui/button"
import { Skeleton } from "~/components/ui/skeleton"
import type { ShellMe } from "~/features/shell/shell-data"
import { useGetV1Balances, useGetV1Groups } from "~/generated/api/client"
import { pluralize } from "~/lib/plural"

import { CreateGroupDialog } from "./create-group-dialog"
import { type CurrencyTotal, myGroupNet } from "./group-balance"
import { groupKind } from "./group-kind"
import { GroupKindIcon } from "./group-kind-icon"

export type GroupsIndexProps = {
  createOnLoad?: boolean
  me: ShellMe
}

function GroupBalance({ totals }: { totals: CurrencyTotal[] }) {
  if (totals.length === 0) {
    return <span className="text-muted-foreground text-sm">settled up</span>
  }

  return (
    <span className="flex flex-col items-end gap-0.5">
      {totals.map((total) => (
        <span
          className={
            total.amountMinor > 0 ? "text-owed text-xs" : "text-owe text-xs"
          }
          key={total.currency}
        >
          {total.amountMinor > 0 ? "you are owed" : "you owe"}{" "}
          <Money
            amountMinor={Math.abs(total.amountMinor)}
            className="font-medium"
            currency={total.currency}
            tone={total.amountMinor > 0 ? "owed" : "owe"}
          />
        </span>
      ))}
    </span>
  )
}

function GroupCard({
  group,
  totals,
}: {
  group: {
    id: string
    kind: string
    members: { id: string; is_placeholder: boolean; name: string }[] | null
    name: string
  }
  totals: CurrencyTotal[]
}) {
  const members = group.members ?? []
  const kind = groupKind(group.kind)

  return (
    <Link
      className="group flex flex-col gap-3 rounded-[10px] border border-border bg-card p-4 shadow-[0_1px_0_0_var(--border)] transition-colors hover:border-primary/35 focus-visible:outline-none focus-visible:ring-2 focus-visible:ring-ring/40"
      to={`/app/groups/${group.id}`}
    >
      <div className="flex items-start gap-3">
        <GroupKindIcon kind={group.kind} />
        <div className="min-w-0 flex-1">
          <p className="truncate font-heading font-semibold text-base tracking-tight">
            {group.name}
          </p>
          <p className="text-muted-foreground text-xs">
            {kind.label} · {pluralize(members.length, "person", "people")}
          </p>
        </div>
        <AvatarStack people={members} max={4} size="sm" />
      </div>
      <div className="mt-auto flex items-end justify-between gap-3 border-border border-t border-dashed pt-3">
        <span className="text-muted-foreground text-xs">Your balance</span>
        <GroupBalance totals={totals} />
      </div>
    </Link>
  )
}

function GroupsSkeleton() {
  return (
    <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
      {["one", "two", "three", "four", "five", "six"].map((key) => (
        <div
          className="flex h-[126px] flex-col gap-3 rounded-[10px] border border-border bg-card p-4"
          key={key}
        >
          <div className="flex items-center gap-3">
            <Skeleton className="size-9 rounded-[9px]" />
            <div className="flex-1 space-y-1.5">
              <Skeleton className="h-4 w-2/3" />
              <Skeleton className="h-3 w-1/3" />
            </div>
          </div>
          <Skeleton className="mt-auto h-3 w-1/2" />
        </div>
      ))}
    </div>
  )
}

export function GroupsIndex({ createOnLoad = false, me }: GroupsIndexProps) {
  const navigate = useNavigate()
  const [createOpen, setCreateOpen] = useState(createOnLoad)
  const groupsQuery = useGetV1Groups({ include_archived: true })
  const balancesQuery = useGetV1Balances()

  const groups =
    groupsQuery.data?.status === 200 ? (groupsQuery.data.data.groups ?? []) : []
  const balances =
    balancesQuery.data?.status === 200 ? balancesQuery.data.data.groups : null

  const active = groups.filter((group) => !group.archived_at)
  const archived = groups.filter((group) => group.archived_at)

  const handleCreateOpenChange = (open: boolean) => {
    setCreateOpen(open)
    if (!open && createOnLoad) {
      navigate("/app/groups", { replace: true })
    }
  }

  const totalsFor = (groupId: string) => myGroupNet(balances, groupId)

  return (
    <div className="py-5 lg:py-8">
      <header className="flex flex-wrap items-end justify-between gap-3">
        <div>
          <p className="font-medium text-[10px] text-ink-accent uppercase tracking-[0.18em]">
            {active.length} active
          </p>
          <h1 className="mt-1 font-heading font-semibold text-4xl tracking-tight">
            Groups
          </h1>
        </div>
        <Button onClick={() => setCreateOpen(true)}>
          <UsersRound />
          New group
        </Button>
      </header>

      <p className="mt-3 max-w-2xl text-muted-foreground text-sm leading-relaxed">
        Every group keeps its own members, currency and default split. Homes,
        trips and couples are all just groups.
      </p>

      <div className="mt-5 lg:mt-6">
        {groupsQuery.isLoading ? (
          <GroupsSkeleton />
        ) : groupsQuery.isError ? (
          <EmptyState
            action={
              <Button
                onClick={() => {
                  void groupsQuery.refetch()
                }}
                variant="outline"
              >
                <RefreshCw />
                Try again
              </Button>
            }
            description="We could not load your groups. Check the connection and try again."
            icon={UsersRound}
            title="Groups did not load"
          />
        ) : active.length === 0 ? (
          <EmptyState
            action={
              <Button onClick={() => setCreateOpen(true)}>
                <UsersRound />
                Create your first group
              </Button>
            }
            description="Start with a home, a trip, or the people you split bills with. Add expenses and ChipIn keeps the balances."
            icon={UsersRound}
            title="No groups yet"
          />
        ) : (
          <div className="grid gap-3 sm:grid-cols-2 xl:grid-cols-3">
            {active.map((group) => (
              <GroupCard
                group={group}
                key={group.id}
                totals={totalsFor(group.id)}
              />
            ))}
          </div>
        )}

        {archived.length > 0 && (
          <details className="group mt-5 rounded-[10px] border border-border border-dashed bg-card/60">
            <summary className="flex cursor-pointer list-none items-center gap-2 px-4 py-3 text-sm [&::-webkit-details-marker]:hidden">
              <span className="text-muted-foreground">Archived groups</span>
              <span className="inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-muted px-1.5 font-medium text-[11px] text-muted-foreground">
                {archived.length}
              </span>
              <ChevronDown className="ml-auto size-4 text-muted-foreground transition-transform group-open:rotate-180" />
            </summary>
            <div className="grid gap-2 border-border border-t border-dashed p-2 sm:grid-cols-2">
              {archived.map((group) => {
                const totals = totalsFor(group.id)

                return (
                  <Link
                    className="flex items-center gap-2.5 rounded-lg px-2.5 py-2 transition-colors hover:bg-muted/60"
                    key={group.id}
                    to={`/app/groups/${group.id}`}
                  >
                    <GroupKindIcon kind={group.kind} size="sm" />
                    <span className="min-w-0 flex-1 truncate text-sm">
                      {group.name}
                    </span>
                    <GroupBalance totals={totals} />
                  </Link>
                )
              })}
            </div>
          </details>
        )}
      </div>

      <CreateGroupDialog
        defaultCurrency={me.defaultCurrency}
        onOpenChange={handleCreateOpenChange}
        open={createOpen}
      />
    </div>
  )
}

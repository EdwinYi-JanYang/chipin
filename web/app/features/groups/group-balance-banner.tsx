import { Money } from "~/components/money"
import { Skeleton } from "~/components/ui/skeleton"
import { displayName } from "~/lib/person-name"
import { cn } from "~/lib/utils"

import type { CurrencyTotal, DebtLine } from "./group-balance"
import { SimplifiedTag } from "./simplified-tag"

export type GroupBalanceBannerProps = {
  debts: readonly DebtLine[] | null
  isLoading: boolean
  meId: string
  myNet: CurrencyTotal[]
  onShowBalances: () => void
  simplified: boolean
}

const MAX_VISIBLE_DEBTS = 4

function DebtRow({ debt, meId }: { debt: DebtLine; meId: string }) {
  const isMine = debt.from.id === meId || debt.to.id === meId
  const iOwe = debt.from.id === meId
  const owesMe = debt.to.id === meId

  return (
    <li className="flex items-baseline gap-2 text-sm">
      <span className="min-w-0 flex-1 truncate text-muted-foreground">
        {iOwe ? (
          <>
            You owe{" "}
            <span className="font-medium text-foreground">
              {displayName(debt.to, meId)}
            </span>
          </>
        ) : owesMe ? (
          <>
            <span className="font-medium text-foreground">
              {displayName(debt.from, meId)}
            </span>{" "}
            owes you
          </>
        ) : (
          <>
            <span className="font-medium text-foreground">
              {displayName(debt.from, meId)}
            </span>{" "}
            owes{" "}
            <span className="font-medium text-foreground">
              {displayName(debt.to, meId)}
            </span>
          </>
        )}
      </span>
      <Money
        amountMinor={debt.amountMinor}
        className={cn("shrink-0 text-sm", isMine && "font-medium")}
        currency={debt.currency}
        tone={iOwe ? "owe" : owesMe ? "owed" : "muted"}
      />
    </li>
  )
}

export function GroupBalanceBanner({
  debts,
  isLoading,
  meId,
  myNet,
  onShowBalances,
  simplified,
}: GroupBalanceBannerProps) {
  const owed = myNet.filter((total) => total.amountMinor > 0)
  const owe = myNet.filter((total) => total.amountMinor < 0)
  const settled = owed.length === 0 && owe.length === 0
  const visibleDebts = (debts ?? []).slice(0, MAX_VISIBLE_DEBTS)
  const hiddenCount = (debts ?? []).length - visibleDebts.length

  return (
    <section className="mt-4 overflow-hidden rounded-[10px] border border-border bg-card shadow-[0_1px_0_0_var(--border)]">
      <div className="grid sm:grid-cols-[minmax(0,260px)_minmax(0,1fr)]">
        <div className="p-4 sm:p-5">
          <p className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.16em]">
            Your balance
          </p>
          {isLoading ? (
            <div className="mt-3 space-y-2">
              <Skeleton className="h-3 w-24" />
              <Skeleton className="h-8 w-32" />
            </div>
          ) : settled ? (
            <p className="mt-2 font-heading font-semibold text-2xl">
              Settled up
            </p>
          ) : (
            <div className="mt-2 grid gap-2">
              {owed.map((total) => (
                <div key={total.currency}>
                  <p className="text-owed text-xs">you are owed</p>
                  <Money
                    amountMinor={total.amountMinor}
                    className="font-heading font-semibold text-3xl"
                    currency={total.currency}
                    tone="owed"
                  />
                </div>
              ))}
              {owe.map((total) => (
                <div key={total.currency}>
                  <p className="text-owe text-xs">you owe</p>
                  <Money
                    amountMinor={Math.abs(total.amountMinor)}
                    className="font-heading font-semibold text-3xl"
                    currency={total.currency}
                    tone="owe"
                  />
                </div>
              ))}
            </div>
          )}
        </div>

        <div className="border-border border-t border-dashed p-4 sm:border-t-0 sm:border-l sm:p-5">
          <div className="flex items-center gap-2">
            <h2 className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.16em]">
              Who owes whom
            </h2>
            <SimplifiedTag simplified={simplified} />
            <button
              className="ml-auto text-muted-foreground text-xs underline-offset-4 hover:text-foreground hover:underline"
              onClick={onShowBalances}
              type="button"
            >
              All balances
            </button>
          </div>

          {isLoading ? (
            <div className="mt-3 space-y-2">
              <Skeleton className="h-3 w-40" />
              <Skeleton className="h-3 w-32" />
            </div>
          ) : visibleDebts.length === 0 ? (
            <p className="mt-2 text-muted-foreground text-sm">
              Everyone is settled up.
            </p>
          ) : (
            <ul className="mt-2 grid gap-1.5">
              {visibleDebts.map((debt) => (
                <DebtRow
                  debt={debt}
                  key={`${debt.from.id}-${debt.to.id}-${debt.currency}`}
                  meId={meId}
                />
              ))}
              {hiddenCount > 0 ? (
                <li>
                  <button
                    className="text-muted-foreground text-xs underline-offset-4 hover:text-foreground hover:underline"
                    onClick={onShowBalances}
                    type="button"
                  >
                    +{hiddenCount} more
                  </button>
                </li>
              ) : null}
            </ul>
          )}
        </div>
      </div>
    </section>
  )
}

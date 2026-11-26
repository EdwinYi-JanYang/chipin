import { Money } from "~/components/money"
import { cn } from "~/lib/utils"

export type BalanceLabelProps = {
  amountMinor: number
  currency: string
  className?: string
}

export function BalanceLabel({
  amountMinor,
  currency,
  className,
}: BalanceLabelProps) {
  if (amountMinor === 0) {
    return (
      <span className={cn("text-muted-foreground text-sm", className)}>
        settled up
      </span>
    )
  }

  const isOwed = amountMinor > 0

  return (
    <span
      className={cn(
        "inline-flex flex-wrap items-baseline gap-1 text-sm",
        isOwed ? "text-owed" : "text-owe",
        className
      )}
    >
      {isOwed ? "you are owed" : "you owe"}
      <Money
        amountMinor={Math.abs(amountMinor)}
        className="font-medium"
        currency={currency}
        tone={isOwed ? "owed" : "owe"}
      />
    </span>
  )
}

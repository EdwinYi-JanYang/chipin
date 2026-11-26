import { Input } from "~/components/ui/input"
import { evaluateAmountExpression } from "~/lib/amount-expression"
import { CURRENCY_OPTIONS } from "~/lib/currencies"
import { formatMoney } from "~/lib/money"

export type AmountFieldProps = {
  amount: string
  currency: string
  error?: string | null
  itemized: boolean
  itemizedTotalMinor: number
  onAmountChange: (value: string) => void
  onCurrencyChange: (currency: string) => void
}

export function AmountField({
  amount,
  currency,
  error,
  itemized,
  itemizedTotalMinor,
  onAmountChange,
  onCurrencyChange,
}: AmountFieldProps) {
  const result = evaluateAmountExpression(amount, currency)

  return (
    <div className="space-y-1.5">
      <div className="flex items-center gap-2">
        <Input
          aria-label={`Amount in ${currency}`}
          className="h-12 flex-1 font-mono text-lg"
          disabled={itemized}
          inputMode="decimal"
          onChange={(event) => onAmountChange(event.target.value)}
          placeholder="0.00"
          value={itemized ? formatMoney(itemizedTotalMinor, currency) : amount}
        />
        <select
          aria-label="Currency"
          className="h-12 w-28 rounded-md border border-input bg-card px-2 font-mono text-sm"
          onChange={(event) => onCurrencyChange(event.target.value)}
          value={currency}
        >
          {CURRENCY_OPTIONS.map((option) => (
            <option key={option.code} value={option.code}>
              {option.code}
            </option>
          ))}
        </select>
      </div>
      <div className="flex items-center justify-between gap-2 px-1">
        <span className="text-muted-foreground text-xs">
          {itemized
            ? "Fills in from the items and extras"
            : result.ok && amount.trim() !== ""
              ? `= ${formatMoney(result.amountMinor, currency)}`
              : "Try 12.50+8*2"}
        </span>
        {!result.ok && result.error.code !== "empty" && !itemized ? (
          <span className="text-destructive text-xs">
            {result.error.message}
          </span>
        ) : null}
      </div>
      {error ? <p className="text-destructive text-xs">{error}</p> : null}
    </div>
  )
}

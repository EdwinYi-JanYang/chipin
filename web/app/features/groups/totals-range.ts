export type TotalsPreset =
  | "this-month"
  | "last-3-months"
  | "this-year"
  | "all-time"

export type TotalsRange = {
  dateFrom: string | null
  dateTo: string | null
}

export const TOTALS_PRESETS: readonly { id: TotalsPreset; label: string }[] = [
  { id: "this-month", label: "This month" },
  { id: "last-3-months", label: "Last 3 months" },
  { id: "this-year", label: "This year" },
  { id: "all-time", label: "All time" },
]

const pad = (value: number) => String(value).padStart(2, "0")

export const isoDate = (date: Date): string =>
  `${date.getFullYear()}-${pad(date.getMonth() + 1)}-${pad(date.getDate())}`

export const totalsRange = (preset: TotalsPreset, today: Date): TotalsRange => {
  const dateTo = isoDate(today)

  switch (preset) {
    case "this-month":
      return {
        dateFrom: isoDate(new Date(today.getFullYear(), today.getMonth(), 1)),
        dateTo,
      }
    case "last-3-months":
      return {
        dateFrom: isoDate(
          new Date(today.getFullYear(), today.getMonth() - 2, 1)
        ),
        dateTo,
      }
    case "this-year":
      return {
        dateFrom: isoDate(new Date(today.getFullYear(), 0, 1)),
        dateTo,
      }
    default:
      return { dateFrom: null, dateTo: null }
  }
}

export const rangeFilters = (
  range: TotalsRange
): { date_from?: string; date_to?: string } => ({
  ...(range.dateFrom ? { date_from: range.dateFrom } : {}),
  ...(range.dateTo ? { date_to: range.dateTo } : {}),
})

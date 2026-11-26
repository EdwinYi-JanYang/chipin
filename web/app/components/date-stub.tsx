import { cn } from "~/lib/utils"

export type DateStubProps = {
  date: string
  className?: string
}

const DATE_PATTERN = /^(\d{4})-(\d{2})-(\d{2})$/

const parseDateValue = (value: string) => {
  const match = DATE_PATTERN.exec(value)
  if (!match) {
    return null
  }

  const date = new Date(
    Number(match[1]),
    Number(match[2]) - 1,
    Number(match[3])
  )

  return Number.isNaN(date.getTime()) ? null : date
}

export function DateStub({ date, className }: DateStubProps) {
  const parsed = parseDateValue(date)

  return (
    <time
      className={cn(
        "inline-flex w-9 shrink-0 flex-col items-center rounded-md border border-border bg-card py-1",
        className
      )}
      dateTime={date}
    >
      <span className="font-medium text-[9px] text-muted-foreground uppercase tracking-[0.14em]">
        {parsed
          ? new Intl.DateTimeFormat("en-US", { month: "short" }).format(parsed)
          : "—"}
      </span>
      <span className="font-heading font-semibold text-base tabular-nums leading-none">
        {parsed
          ? new Intl.DateTimeFormat("en-US", { day: "numeric" }).format(parsed)
          : "—"}
      </span>
    </time>
  )
}

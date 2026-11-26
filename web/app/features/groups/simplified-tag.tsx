import { Info } from "lucide-react"

import {
  Tooltip,
  TooltipContent,
  TooltipTrigger,
} from "~/components/ui/tooltip"

export function SimplifiedTag({ simplified }: { simplified: boolean }) {
  return (
    <Tooltip>
      <TooltipTrigger
        render={
          <button
            className="inline-flex cursor-help items-center gap-1 rounded-full border border-border bg-muted/60 px-2 py-0.5 font-medium text-[10px] text-muted-foreground uppercase tracking-[0.12em]"
            type="button"
          />
        }
      >
        {simplified ? "simplified" : "pairwise"}
        <Info className="size-3" />
      </TooltipTrigger>
      <TooltipContent>
        {simplified
          ? "ChipIn nets everyone's balances across the whole group, so the fewest payments settle all of it."
          : "Debts follow each expense: whoever paid is owed back by everyone who shared it. Turn on simplify debts to net them."}
      </TooltipContent>
    </Tooltip>
  )
}

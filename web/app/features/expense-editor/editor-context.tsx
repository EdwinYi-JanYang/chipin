import { HandCoins, Plus } from "lucide-react"
import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useMemo,
  useState,
} from "react"

import { Button } from "~/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "~/components/ui/dialog"

export type ExpenseEditorMode = "expense" | "payment"

export type ExpenseEditorPreset = {
  contextLabel?: string
  groupId?: string
  mode?: ExpenseEditorMode
  personId?: string
}

type ExpenseEditorContextValue = {
  openExpenseEditor: (preset?: ExpenseEditorPreset) => void
}

const ExpenseEditorContext = createContext<ExpenseEditorContextValue | null>(
  null
)

export function useExpenseEditor() {
  const context = useContext(ExpenseEditorContext)

  if (!context) {
    throw new Error(
      "useExpenseEditor must be used inside ExpenseEditorProvider"
    )
  }

  return context
}

function ExpenseEditorPlaceholder({
  onOpenChange,
  open,
  preset,
}: {
  onOpenChange: (open: boolean) => void
  open: boolean
  preset: ExpenseEditorPreset | null
}) {
  const isPayment = preset?.mode === "payment"
  const Icon = isPayment ? HandCoins : Plus

  return (
    <Dialog onOpenChange={onOpenChange} open={open}>
      <DialogContent className="max-w-xl">
        <DialogHeader>
          <span className="mb-2 inline-flex size-10 items-center justify-center rounded-full bg-primary/10 text-primary">
            <Icon className="size-5" />
          </span>
          <DialogTitle>
            {isPayment ? "Record payment" : "Add expense"}
          </DialogTitle>
          <DialogDescription>
            {isPayment
              ? "The payment form opens here. Debt selection, amount and date fields land with the payments work."
              : "The editor opens here. Split methods, the arithmetic amount field and the live preview land with the expense work."}
          </DialogDescription>
        </DialogHeader>
        {preset?.contextLabel && (
          <div className="mx-6 grid gap-1 rounded-lg border border-border border-dashed bg-muted/40 px-4 py-3">
            <p className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.14em]">
              Payment
            </p>
            <p className="font-mono text-sm">{preset.contextLabel}</p>
          </div>
        )}
        <div className="mx-6 mb-2 grid gap-3 rounded-lg border border-border border-dashed bg-muted/40 p-4 text-muted-foreground text-sm">
          <p>
            For now this placeholder keeps every{" "}
            {isPayment ? "payment" : "expense"} entry point wired to one dialog.
          </p>
        </div>
        <DialogFooter>
          <Button onClick={() => onOpenChange(false)} variant="outline">
            Close
          </Button>
        </DialogFooter>
      </DialogContent>
    </Dialog>
  )
}

export function ExpenseEditorProvider({ children }: { children: ReactNode }) {
  const [preset, setPreset] = useState<ExpenseEditorPreset | null>(null)

  const openExpenseEditor = useCallback((nextPreset?: ExpenseEditorPreset) => {
    setPreset(nextPreset ?? {})
  }, [])

  const value = useMemo(() => ({ openExpenseEditor }), [openExpenseEditor])

  return (
    <ExpenseEditorContext.Provider value={value}>
      {children}
      <ExpenseEditorPlaceholder
        onOpenChange={(open) => {
          if (!open) {
            setPreset(null)
          }
        }}
        open={preset !== null}
        preset={preset}
      />
    </ExpenseEditorContext.Provider>
  )
}

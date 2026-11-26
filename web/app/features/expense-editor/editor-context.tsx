import {
  createContext,
  type ReactNode,
  useCallback,
  useContext,
  useMemo,
  useState,
} from "react"

import { ExpenseEditorDialog } from "./expense-editor-dialog"

export type ExpenseEditorOpenOptions = {
  groupId?: string
  personIds?: string[]
  expenseId?: string
  duplicateOfId?: string
}

type ExpenseEditorRequest = {
  key: number
  options: ExpenseEditorOpenOptions
}

type ExpenseEditorContextValue = {
  open: (options?: ExpenseEditorOpenOptions) => void
  openExpenseEditor: (options?: ExpenseEditorOpenOptions) => void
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

export function useOptionalExpenseEditor() {
  return useContext(ExpenseEditorContext)
}

export function ExpenseEditorProvider({ children }: { children: ReactNode }) {
  const [request, setRequest] = useState<ExpenseEditorRequest | null>(null)

  const open = useCallback((options?: ExpenseEditorOpenOptions) => {
    setRequest((current) => ({
      key: (current?.key ?? 0) + 1,
      options: options ?? {},
    }))
  }, [])

  const value = useMemo<ExpenseEditorContextValue>(
    () => ({ open, openExpenseEditor: open }),
    [open]
  )

  return (
    <ExpenseEditorContext.Provider value={value}>
      {children}
      <ExpenseEditorDialog
        key={request?.key ?? "closed"}
        onClose={() => setRequest(null)}
        open={request !== null}
        options={request?.options ?? {}}
      />
    </ExpenseEditorContext.Provider>
  )
}

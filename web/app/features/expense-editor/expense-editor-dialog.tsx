import { useQueryClient } from "@tanstack/react-query"
import {
  CalendarDays,
  FileText,
  ImagePlus,
  Loader2,
  Trash2,
} from "lucide-react"
import { useEffect, useMemo, useReducer, useRef, useState } from "react"
import { toast } from "sonner"
import { Button } from "~/components/ui/button"
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
} from "~/components/ui/dialog"
import { Input } from "~/components/ui/input"
import { Textarea } from "~/components/ui/textarea"
import {
  useDeleteV1ExpensesByExpenseIdReceipt,
  useGetV1Categories,
  useGetV1ExpensesByExpenseId,
  useGetV1Groups,
  useGetV1Me,
  usePostV1Expenses,
  usePostV1ExpensesPreview,
  usePostV1Friends,
  usePutV1ExpensesByExpenseId,
  usePutV1ExpensesByExpenseIdReceipt,
} from "~/generated/api/client"
import type {
  Expense,
  Input as ExpenseInput,
  PreviewShareBody,
} from "~/generated/api/model"
import { evaluateAmountExpression } from "~/lib/amount-expression"
import { successData } from "~/lib/api-response"
import { CURRENCY_OPTIONS } from "~/lib/currencies"
import { stopHotkeyPropagation } from "~/lib/hotkey-guard"
import { formatMoney } from "~/lib/money"
import { ApiError } from "~/lib/orval-fetch"
import { cn } from "~/lib/utils"
import { guessCategory } from "./category-guess"
import {
  CategoryPicker,
  type EditorCategory,
  fallbackCategories,
} from "./category-picker"
import type { ExpenseEditorOpenOptions } from "./editor-context"
import {
  buildExpenseInput,
  createEditorState,
  type ExpenseEditorState,
  editorTotalMinor,
  expenseEditorReducer,
  groupDefaultSplit,
  itemTotalMinor,
  nextExpenseState,
  offsetDateISO,
  paidMinor,
  payerRemainingMinor,
  REPEAT_LABELS,
  REPEAT_OPTIONS,
  type RepeatOption,
  SPLIT_METHOD_SENTENCE,
  stateFromExpense,
  todayISO,
} from "./editor-state"
import { PaidByPanel } from "./paid-by-panel"
import { SplitPanel } from "./split-panel"
import {
  type EditorPerson,
  toEditorPerson,
  useEditorDirectory,
} from "./use-editor-data"
import { WithPicker } from "./with-picker"

export type ExpenseEditorDialogProps = {
  onClose: () => void
  open: boolean
  options: ExpenseEditorOpenOptions
}

type FieldName =
  | "amount"
  | "category"
  | "date"
  | "description"
  | "general"
  | "payer"
  | "split"
  | "with"

type FieldError = {
  field: FieldName
  message: string
}

const errorMessage = (error: unknown) =>
  error instanceof Error && error.message !== ""
    ? error.message
    : "Something went wrong. Please try again."

const fieldForError = (message: string): FieldName => {
  const lower = message.toLowerCase()
  if (lower.includes("payer") || lower.includes("paid")) {
    return "payer"
  }
  if (
    lower.includes("split") ||
    lower.includes("percent") ||
    lower.includes("share") ||
    lower.includes("adjust") ||
    lower.includes("item") ||
    lower.includes("owed") ||
    lower.includes("assign")
  ) {
    return "split"
  }
  if (lower.includes("description")) {
    return "description"
  }
  if (lower.includes("categor")) {
    return "category"
  }
  if (lower.includes("date") || lower.includes("repeat")) {
    return "date"
  }
  if (
    lower.includes("currency") ||
    lower.includes("amount") ||
    lower.includes("total")
  ) {
    return "amount"
  }
  return "general"
}

const errorField = (error: unknown): FieldError => {
  const message = errorMessage(error)
  if (error instanceof ApiError) {
    return {
      field: fieldForError(message),
      message,
    }
  }
  return { field: "general", message }
}

const nameList = (names: string[]) => {
  if (names.length === 0) {
    return "nobody"
  }
  if (names.length === 1) {
    return names[0]
  }
  if (names.length === 2) {
    return `${names[0]} and ${names[1]}`
  }

  return `${names.slice(0, -1).join(", ")} and ${names.at(-1)}`
}

const _splitValueForMethod = (state: ExpenseEditorState) => {
  switch (state.splitMethod) {
    case "exact":
      return "0.00"
    case "percent":
      return "0"
    case "shares":
      return "1"
    default:
      return ""
  }
}

const newCategoryList = (
  categories:
    | { id: string; label: string; section: string; section_label: string }[]
    | null
): EditorCategory[] =>
  categories && categories.length > 0
    ? categories.map((category) => ({
        id: category.id,
        label: category.label,
        section: category.section,
        sectionLabel: category.section_label,
      }))
    : [...fallbackCategories]

const initialEditorState = (input: {
  defaultCurrency: string
  expense: Expense | null
  groups: {
    currency: string
    id: string
    members: { id: string; weight: number | null }[]
  }[]
  meId: string
  options: ExpenseEditorOpenOptions
  today: string
}) => {
  const { options } = input
  if (options.expenseId || options.duplicateOfId) {
    if (!input.expense) {
      return null
    }
    return stateFromExpense(input.expense, {
      date: input.today,
      mode: options.duplicateOfId ? "duplicate" : "edit",
    })
  }

  const group = input.groups.find(
    (candidate) => candidate.id === options.groupId
  )
  const seed = createEditorState({
    currency: group?.currency ?? input.defaultCurrency,
    date: input.today,
    groupId: options.groupId,
    meId: input.meId,
    personIds: group
      ? group.members.map((member) => member.id)
      : (options.personIds ?? []),
  })
  if (!group) {
    return seed
  }

  const defaults = groupDefaultSplit(
    group.members.map((member) => ({
      personId: member.id,
      weight: member.weight,
    }))
  )
  return expenseEditorReducer(seed, {
    type: "setSplitMethod",
    method: defaults.method,
    weights: defaults.weights,
  })
}

export function ExpenseEditorDialog({
  onClose,
  open,
  options,
}: ExpenseEditorDialogProps) {
  const meQuery = useGetV1Me({ query: { enabled: open } })
  const groupsQuery = useGetV1Groups(
    { include_archived: false },
    { query: { enabled: open } }
  )
  const categoriesQuery = useGetV1Categories({ query: { enabled: open } })
  const targetId = options.expenseId ?? options.duplicateOfId ?? ""
  const expenseQuery = useGetV1ExpensesByExpenseId(targetId, {
    query: { enabled: open && targetId !== "" },
  })
  const [today] = useState(() => todayISO())

  const meBody = successData(meQuery.data?.data)
  const me = meBody ? toEditorPerson(meBody) : null
  const groups = useMemo(
    () =>
      (successData(groupsQuery.data?.data)?.groups ?? []).map((group) => ({
        currency: group.default_currency,
        id: group.id,
        members: (group.members ?? []).map((member) => ({
          id: member.id,
          weight: member.default_weight ?? null,
        })),
        name: group.name,
      })),
    [groupsQuery.data]
  )
  const expense = successData(expenseQuery.data?.data)
  const ready =
    open &&
    me !== null &&
    !groupsQuery.isLoading &&
    (targetId === "" || (!expenseQuery.isLoading && expense !== null))

  const initialState = useMemo(
    () =>
      ready && me
        ? initialEditorState({
            defaultCurrency: meBody?.default_currency ?? "USD",
            expense,
            groups,
            meId: me.id,
            options,
            today,
          })
        : null,
    [ready, me, meBody, expense, groups, options, today]
  )

  const groupName = expense
    ? expense.group_name ||
      (groups.find((group) => group.id === expense.group_id)?.name ?? null)
    : (groups.find((group) => group.id === options.groupId)?.name ?? null)
  const categories = newCategoryList(
    successData(categoriesQuery.data?.data)?.categories ?? null
  )

  return (
    <Dialog onOpenChange={(next) => !next && onClose()} open={open}>
      <DialogContent
        className="flex max-h-[min(92svh,880px)] w-[calc(100vw-2rem)] max-w-2xl flex-col gap-0 overflow-hidden p-0 max-sm:top-0 max-sm:left-0 max-sm:h-svh max-sm:max-h-none max-sm:w-full max-sm:max-w-none max-sm:translate-x-0 max-sm:translate-y-0 max-sm:rounded-none max-sm:border-0"
        onKeyDown={stopHotkeyPropagation}
      >
        <DialogHeader className="shrink-0 border-border border-b px-5 py-4 sm:px-6">
          <DialogTitle>
            {targetId === options.duplicateOfId && targetId !== ""
              ? "Duplicate expense"
              : options.expenseId
                ? "Edit expense"
                : "Add expense"}
          </DialogTitle>
          <DialogDescription className="truncate">
            {groupName ?? "Direct expense"}
          </DialogDescription>
        </DialogHeader>
        {ready && initialState && me ? (
          <ExpenseEditorForm
            categories={categories}
            groupName={groupName}
            initialState={initialState}
            me={me}
            onClose={onClose}
          />
        ) : (
          <EditorSkeleton />
        )}
      </DialogContent>
    </Dialog>
  )
}

function EditorSkeleton() {
  return (
    <div className="min-h-0 flex-1 space-y-4 p-5 sm:p-6">
      <div className="h-10 animate-pulse rounded-md bg-muted" />
      <div className="h-11 animate-pulse rounded-md bg-muted" />
      <div className="h-11 animate-pulse rounded-md bg-muted" />
      <div className="h-24 animate-pulse rounded-md bg-muted" />
      <div className="h-10 w-2/3 animate-pulse rounded-md bg-muted" />
    </div>
  )
}

type ExpenseEditorFormProps = {
  categories: readonly EditorCategory[]
  groupName: string | null
  initialState: ExpenseEditorState
  me: EditorPerson
  onClose: () => void
}

function ExpenseEditorForm({
  categories,
  groupName,
  initialState,
  me,
  onClose,
}: ExpenseEditorFormProps) {
  const queryClient = useQueryClient()
  const [state, dispatch] = useReducer(expenseEditorReducer, initialState)
  const [withQuery, setWithQuery] = useState("")
  const [debouncedQuery, setDebouncedQuery] = useState("")
  const [extraPeople, setExtraPeople] = useState<EditorPerson[]>([])
  const [saveError, setSaveError] = useState<FieldError | null>(null)
  const [saving, setSaving] = useState(false)
  const [previewShares, setPreviewShares] = useState<PreviewShareBody[] | null>(
    null
  )
  const [previewError, setPreviewError] = useState<string | null>(null)
  const [dragOver, setDragOver] = useState(false)
  const [previewUrl, setPreviewUrl] = useState<string | null>(null)
  const fileInputRef = useRef<HTMLInputElement>(null)
  const today = todayISO()

  const directoryQuery = useEditorDirectory(debouncedQuery)
  const directory = useMemo(() => {
    const map = { ...directoryQuery.directory }
    for (const person of extraPeople) {
      map[person.id] = person
    }
    return map
  }, [directoryQuery.directory, extraPeople])
  const activeGroup =
    directoryQuery.groups.find((group) => group.id === state.groupId) ?? null
  const peoplePool = activeGroup
    ? activeGroup.members.map((member) => ({
        email: member.email,
        id: member.id,
        isPlaceholder: member.isPlaceholder,
        name: member.name,
      }))
    : directoryQuery.people

  const createExpense = usePostV1Expenses()
  const updateExpense = usePutV1ExpensesByExpenseId()
  const uploadReceipt = usePutV1ExpensesByExpenseIdReceipt()
  const deleteReceipt = useDeleteV1ExpensesByExpenseIdReceipt()
  const createFriend = usePostV1Friends()
  const previewMutation = usePostV1ExpensesPreview()
  const previewRef = useRef(previewMutation.mutateAsync)
  previewRef.current = previewMutation.mutateAsync

  useEffect(() => {
    const timer = setTimeout(() => setDebouncedQuery(withQuery), 180)
    return () => clearTimeout(timer)
  }, [withQuery])

  useEffect(() => {
    if (!state.receipt) {
      setPreviewUrl(null)
      return
    }

    const url = URL.createObjectURL(state.receipt)
    setPreviewUrl(url)
    return () => URL.revokeObjectURL(url)
  }, [state.receipt])

  const input = buildExpenseInput(state)
  const total = editorTotalMinor(state)
  const canPreview =
    state.description.trim() !== "" &&
    state.peopleIds.length > 0 &&
    total !== null &&
    !(state.splitMethod === "itemized" && state.items.length === 0)
  const previewKey = JSON.stringify(input)

  useEffect(() => {
    let cancelled = false
    if (!canPreview) {
      setPreviewShares(null)
      setPreviewError(null)
      return
    }

    const timer = setTimeout(async () => {
      try {
        const response = await previewRef.current({
          data: JSON.parse(previewKey) as ExpenseInput,
        })
        const body = successData(response.data)
        if (body && !cancelled) {
          setPreviewShares(body.shares ?? [])
          setPreviewError(null)
        }
      } catch (error) {
        if (!cancelled) {
          setPreviewShares(null)
          setPreviewError(errorMessage(error))
        }
      }
    }, 150)

    return () => {
      cancelled = true
      clearTimeout(timer)
    }
  }, [canPreview, previewKey])

  const previewByPerson = useMemo(() => {
    if (!previewShares) {
      return null
    }
    const map: Record<string, number> = {}
    for (const share of previewShares) {
      map[share.person_id] = share.owed_minor
    }
    return map
  }, [previewShares])

  const amountResult = evaluateAmountExpression(state.amount, state.currency)
  const effectiveCategory = state.categoryId ?? guessCategory(state.description)
  const categoryLabel =
    categories.find((category) => category.id === effectiveCategory)?.label ??
    "General"

  const payerNames = state.multiplePayers
    ? state.peopleIds
        .filter(
          (personId) =>
            (state.payers.find((payer) => payer.personId === personId)
              ?.amount ?? "") !== ""
        )
        .map((personId) =>
          personId === me.id ? "you" : (directory[personId]?.name ?? "someone")
        )
    : [
        state.payers[0]?.personId === me.id
          ? "you"
          : (directory[state.payers[0]?.personId ?? ""]?.name ?? "someone"),
      ]

  const togglePanel = (panel: "paid" | "split") => {
    dispatch({
      type: "setPanel",
      panel: state.activePanel === panel ? null : panel,
    })
  }

  const addPerson = (name: string) => {
    createFriend.mutate(
      { data: { name } },
      {
        onError: (error) => toast.error(errorMessage(error)),
        onSuccess: (response) => {
          const created = successData(response.data)
          if (!created) {
            toast.error("ChipIn couldn't add that person.")
            return
          }
          const person = toEditorPerson(created)
          setExtraPeople((current) => [...current, person])
          dispatch({
            type: "setPeople",
            personIds: [...state.peopleIds, person.id],
          })
          setWithQuery("")
          void queryClient.invalidateQueries()
        },
      }
    )
  }

  const removeReceipt = () => {
    if (state.receipt) {
      dispatch({ type: "setReceipt", file: null })
      return
    }
    dispatch({ type: "removeReceipt" })
  }

  const acceptFile = (file: File | null | undefined) => {
    if (!file) {
      return
    }
    if (file.size > 10 * 1024 * 1024) {
      toast.error("That receipt is larger than 10 MB.")
      return
    }
    dispatch({ type: "setReceipt", file })
  }

  const validate = (): FieldError | null => {
    if (state.description.trim() === "") {
      return { field: "description", message: "Add a description." }
    }
    if (state.peopleIds.length === 0) {
      return { field: "with", message: "Add at least one person." }
    }
    if (total === null) {
      return {
        field: "amount",
        message: amountResult.ok
          ? "Enter an amount."
          : amountResult.error.message,
      }
    }
    if (state.multiplePayers && payerRemainingMinor(state) !== 0) {
      return {
        field: "payer",
        message: `Payers paid ${formatMoney(
          paidMinor(state),
          state.currency
        )}, total is ${formatMoney(total, state.currency)}.`,
      }
    }
    if (state.splitMethod === "itemized" && state.items.length === 0) {
      return { field: "split", message: "Add at least one item." }
    }
    return null
  }

  const save = async (mode: "close" | "another") => {
    const localError = validate()
    if (localError) {
      setSaveError(localError)
      return
    }

    setSaveError(null)
    setSaving(true)
    try {
      const response = state.expenseId
        ? await updateExpense.mutateAsync({
            data: input,
            expenseId: state.expenseId,
          })
        : await createExpense.mutateAsync({ data: input })
      const saved = successData(response.data)
      if (!saved) {
        throw new Error("ChipIn couldn't save that expense.")
      }

      if (state.receipt) {
        try {
          await uploadReceipt.mutateAsync({
            data: { file: state.receipt },
            expenseId: saved.id,
          })
        } catch (error) {
          toast.error(
            `Expense saved, but the receipt didn't upload: ${errorMessage(error)}`
          )
        }
      } else if (state.removeReceipt && state.expenseId) {
        try {
          await deleteReceipt.mutateAsync({ expenseId: saved.id })
        } catch (error) {
          toast.error(
            `Expense saved, but the receipt wasn't removed: ${errorMessage(error)}`
          )
        }
      }

      void queryClient.invalidateQueries()
      toast.success(
        state.expenseId
          ? "Expense updated"
          : saved.kind === "payment"
            ? "Payment recorded"
            : "Expense added"
      )

      if (mode === "another") {
        dispatch({
          type: "load",
          state: nextExpenseState(state, { date: today, meId: me.id }),
        })
        setSaveError(null)
        setPreviewShares(null)
        setWithQuery("")
      } else {
        onClose()
      }
    } catch (error) {
      setSaveError(errorField(error))
    } finally {
      setSaving(false)
    }
  }

  const errorFor = (field: FieldName) =>
    saveError?.field === field ? saveError.message : null

  const itemizedTotal = itemTotalMinor(state)

  return (
    <div
      className="flex min-h-0 flex-1 flex-col"
      onPaste={(event) => {
        const file = [...event.clipboardData.files].find((candidate) =>
          candidate.type.startsWith("image/")
        )
        if (!file) {
          return
        }
        event.preventDefault()
        acceptFile(file)
      }}
    >
      <div className="min-h-0 flex-1 space-y-5 overflow-y-auto px-5 py-5 sm:px-6">
        <div className="space-y-1.5">
          <label
            className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.14em]"
            htmlFor="expense-with"
          >
            With
          </label>
          <div id="expense-with">
            <WithPicker
              adding={createFriend.isPending}
              directory={directory}
              error={errorFor("with")}
              groupId={state.groupId}
              groups={directoryQuery.groups}
              onAddPerson={addPerson}
              onChange={(personIds, groupId) => {
                if (groupId !== state.groupId) {
                  dispatch({
                    type: "setGroup",
                    currency: groupId
                      ? directoryQuery.groups.find(
                          (group) => group.id === groupId
                        )?.currency
                      : undefined,
                    groupId,
                    memberIds: personIds,
                  })
                } else {
                  dispatch({ type: "setPeople", personIds })
                }
              }}
              onQueryChange={setWithQuery}
              onSelectGroup={(group) => {
                const defaults = groupDefaultSplit(
                  group.members.map((member) => ({
                    personId: member.id,
                    weight: member.weight,
                  }))
                )
                dispatch({
                  type: "setGroup",
                  currency: group.currency,
                  groupId: group.id,
                  memberIds: group.members.map((member) => member.id),
                  weights: defaults.weights,
                })
                setWithQuery("")
              }}
              people={peoplePool}
              peopleLoading={directoryQuery.peopleLoading}
              personIds={state.peopleIds}
              query={withQuery}
            />
          </div>
        </div>

        <div className="space-y-1.5">
          <div className="flex items-center gap-2">
            <CategoryPicker
              categories={categories}
              onChange={(categoryId) =>
                dispatch({ type: "setCategory", categoryId })
              }
              picked={state.categoryId !== null}
              value={effectiveCategory}
            />
            <Input
              aria-label="Description"
              autoFocus
              className="h-11 flex-1 text-base"
              onChange={(event) =>
                dispatch({ type: "setDescription", value: event.target.value })
              }
              placeholder="What was it for?"
              value={state.description}
            />
          </div>
          <div className="flex items-center gap-1.5 pl-1">
            <span className="text-muted-foreground text-xs">
              {state.categoryId === null
                ? `Guessing ${categoryLabel} from the description`
                : categoryLabel}
            </span>
          </div>
          {errorFor("description") ? (
            <p className="text-destructive text-xs">
              {errorFor("description")}
            </p>
          ) : null}
          {errorFor("category") ? (
            <p className="text-destructive text-xs">{errorFor("category")}</p>
          ) : null}
        </div>

        <div className="space-y-1.5">
          <div className="flex items-center gap-2">
            <Input
              aria-label={`Amount in ${state.currency}`}
              className="h-12 flex-1 font-mono text-lg"
              disabled={state.splitMethod === "itemized"}
              inputMode="decimal"
              onChange={(event) =>
                dispatch({ type: "setAmount", value: event.target.value })
              }
              placeholder="0.00"
              value={
                state.splitMethod === "itemized"
                  ? formatMoney(itemizedTotal, state.currency)
                  : state.amount
              }
            />
            <select
              aria-label="Currency"
              className="h-12 w-28 rounded-md border border-input bg-card px-2 font-mono text-sm"
              onChange={(event) =>
                dispatch({ type: "setCurrency", currency: event.target.value })
              }
              value={state.currency}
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
              {state.splitMethod === "itemized"
                ? "Fills in from the items and extras"
                : amountResult.ok && state.amount.trim() !== ""
                  ? `= ${formatMoney(amountResult.amountMinor, state.currency)}`
                  : "Try 12.50+8*2"}
            </span>
            {!amountResult.ok &&
            amountResult.error.code !== "empty" &&
            state.splitMethod !== "itemized" ? (
              <span className="text-destructive text-xs">
                {amountResult.error.message}
              </span>
            ) : null}
          </div>
          {errorFor("amount") ? (
            <p className="text-destructive text-xs">{errorFor("amount")}</p>
          ) : null}
        </div>

        <div className="space-y-2">
          <p className="text-muted-foreground text-sm">
            Paid by{" "}
            <button
              aria-expanded={state.activePanel === "paid"}
              className="font-medium text-foreground underline decoration-border decoration-dotted underline-offset-4 hover:decoration-foreground"
              onClick={() => togglePanel("paid")}
              type="button"
            >
              {nameList(payerNames)}
            </button>{" "}
            and split{" "}
            <button
              aria-expanded={state.activePanel === "split"}
              className="font-medium text-foreground underline decoration-border decoration-dotted underline-offset-4 hover:decoration-foreground"
              onClick={() => togglePanel("split")}
              type="button"
            >
              {SPLIT_METHOD_SENTENCE[state.splitMethod]}
            </button>
            .
          </p>
          {state.activePanel === "paid" ? (
            <PaidByPanel
              currency={state.currency}
              directory={directory}
              dispatch={dispatch}
              error={errorFor("payer")}
              meId={me.id}
              state={state}
            />
          ) : null}
          {state.activePanel === "split" ? (
            <SplitPanel
              currency={state.currency}
              directory={directory}
              dispatch={dispatch}
              error={previewError ?? errorFor("split")}
              meId={me.id}
              pending={
                canPreview && previewByPerson === null && previewError === null
              }
              preview={previewByPerson}
              state={state}
            />
          ) : null}
          {errorFor("payer") && state.activePanel !== "paid" ? (
            <p className="text-destructive text-xs">{errorFor("payer")}</p>
          ) : null}
          {errorFor("split") && state.activePanel !== "split" ? (
            <p className="text-destructive text-xs">{errorFor("split")}</p>
          ) : null}
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <span className="flex items-center gap-1.5 text-muted-foreground text-sm">
            <CalendarDays className="size-4" />
            Date
          </span>
          <input
            aria-label="Date"
            className="h-9 rounded-md border border-input bg-card px-2 text-sm"
            onChange={(event) =>
              dispatch({ type: "setDate", value: event.target.value })
            }
            type="date"
            value={state.date}
          />
          <Button
            onClick={() => dispatch({ type: "setDate", value: today })}
            size="xs"
            type="button"
            variant={state.date === today ? "secondary" : "ghost"}
          >
            Today
          </Button>
          <Button
            onClick={() =>
              dispatch({ type: "setDate", value: offsetDateISO(-1) })
            }
            size="xs"
            type="button"
            variant={state.date === offsetDateISO(-1) ? "secondary" : "ghost"}
          >
            Yesterday
          </Button>
          <span className="ml-auto flex items-center gap-1.5">
            <span className="text-muted-foreground text-sm">Repeat</span>
            <select
              aria-label="Repeat"
              className="h-9 rounded-md border border-input bg-card px-2 text-sm"
              onChange={(event) =>
                dispatch({
                  type: "setRepeat",
                  repeat: event.target.value as RepeatOption,
                })
              }
              value={state.repeat}
            >
              {REPEAT_OPTIONS.map((option) => (
                <option key={option} value={option}>
                  {REPEAT_LABELS[option]}
                </option>
              ))}
            </select>
          </span>
          {errorFor("date") ? (
            <p className="w-full text-destructive text-xs">
              {errorFor("date")}
            </p>
          ) : null}
        </div>

        <Textarea
          aria-label="Notes"
          className="min-h-16"
          onChange={(event) =>
            dispatch({ type: "setNotes", value: event.target.value })
          }
          placeholder="Notes (optional)"
          value={state.notes}
        />

        <div className="flex items-center gap-3 rounded-md border border-border border-dashed bg-muted/20 p-2">
          <button
            className={cn(
              "flex min-w-0 flex-1 items-center gap-3 rounded-md p-1 text-left transition-colors",
              dragOver && "bg-accent/60"
            )}
            onClick={() => fileInputRef.current?.click()}
            onDragLeave={() => setDragOver(false)}
            onDragOver={(event) => {
              event.preventDefault()
              setDragOver(true)
            }}
            onDrop={(event) => {
              event.preventDefault()
              setDragOver(false)
              acceptFile(event.dataTransfer.files[0])
            }}
            type="button"
          >
            {previewUrl ? (
              <img
                alt="Receipt preview"
                className="size-12 shrink-0 rounded-md border border-border object-cover"
                src={previewUrl}
              />
            ) : state.receiptUrl && !state.removeReceipt ? (
              <span className="flex size-12 shrink-0 items-center justify-center rounded-md border border-border bg-card text-muted-foreground">
                <FileText className="size-5" />
              </span>
            ) : (
              <span className="flex size-12 shrink-0 items-center justify-center rounded-md border border-border border-dashed bg-card text-muted-foreground">
                <ImagePlus className="size-5" />
              </span>
            )}
            <span className="min-w-0 flex-1">
              <span className="block truncate text-sm">
                {state.receipt
                  ? state.receipt.name
                  : state.receiptUrl && !state.removeReceipt
                    ? "Receipt attached"
                    : "Attach a receipt"}
              </span>
              <span className="block text-muted-foreground text-xs">
                Drag, drop or paste an image or PDF up to 10 MB.
              </span>
            </span>
          </button>
          <input
            accept="image/jpeg,image/png,image/webp,image/heic,application/pdf"
            className="hidden"
            onChange={(event) => {
              acceptFile(event.target.files?.[0])
              event.target.value = ""
            }}
            ref={fileInputRef}
            type="file"
          />
          <span className="flex shrink-0 flex-col items-end gap-1">
            <Button
              onClick={() => fileInputRef.current?.click()}
              size="sm"
              type="button"
              variant="outline"
            >
              {state.receipt || (state.receiptUrl && !state.removeReceipt)
                ? "Replace"
                : "Attach"}
            </Button>
            {state.receipt || (state.receiptUrl && !state.removeReceipt) ? (
              <span className="flex items-center gap-1">
                {state.receiptUrl && !state.removeReceipt ? (
                  <a
                    className="text-muted-foreground text-xs underline underline-offset-2 hover:text-foreground"
                    href={state.receiptUrl}
                    rel="noreferrer"
                    target="_blank"
                  >
                    View
                  </a>
                ) : null}
                <Button
                  aria-label="Remove receipt"
                  onClick={removeReceipt}
                  size="icon-xs"
                  type="button"
                  variant="ghost"
                >
                  <Trash2 />
                </Button>
              </span>
            ) : null}
          </span>
        </div>
      </div>

      <DialogFooter className="shrink-0 flex-row items-center justify-end gap-2 bg-card px-5 py-3 sm:px-6">
        {saveError?.field === "general" ? (
          <p className="mr-auto text-destructive text-sm">
            {saveError.message}
          </p>
        ) : (
          <p className="mr-auto hidden text-muted-foreground text-xs sm:block">
            {groupName ? `${groupName} · ` : ""}
            <span className="font-mono">
              {typeof navigator !== "undefined" &&
              navigator.platform.includes("Mac")
                ? "⌘"
                : "Ctrl"}
              +Enter
            </span>{" "}
            to save
          </p>
        )}
        {!state.expenseId ? (
          <Button
            onClick={() => save("another")}
            type="button"
            variant="outline"
          >
            Save and add another
          </Button>
        ) : null}
        <Button disabled={saving} onClick={() => save("close")} type="button">
          {saving ? <Loader2 className="animate-spin" /> : null}
          {state.expenseId ? "Update" : "Save"}
        </Button>
      </DialogFooter>
    </div>
  )
}

import { useQueryClient } from "@tanstack/react-query"
import {
  ArrowLeft,
  BellRing,
  CalendarPlus,
  ChevronRight,
  HandCoins,
  MoreHorizontal,
  Pencil,
  Trash2,
  UserRound,
} from "lucide-react"
import { useState } from "react"
import { Link, useNavigate, useParams } from "react-router"
import { toast } from "sonner"

import { BalanceLabel } from "~/components/balance-label"
import { EmptyState } from "~/components/empty-state"
import { ExpenseList } from "~/components/expense-list"
import { Money } from "~/components/money"
import { PersonAvatar } from "~/components/person-avatar"
import {
  AlertDialog,
  AlertDialogAction,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "~/components/ui/alert-dialog"
import { Button } from "~/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import { Skeleton } from "~/components/ui/skeleton"
import { useExpenseEditor } from "~/features/expense-editor/editor-context"
import { useSettleUp } from "~/features/settle-up/settle-up-context"
import { errorMessage } from "~/features/shell/error-message"
import {
  useDeleteV1FriendsByPersonId,
  useGetV1FriendsByPersonIdBalance,
  usePostV1Reminders,
} from "~/generated/api/client"
import { successData } from "~/lib/api-response"
import { cn } from "~/lib/utils"

import { EditPersonDialog } from "./edit-person-dialog"
import { friendBalanceLines, outstandingBalances } from "./friend"

export function FriendView() {
  const { personId } = useParams<{ personId: string }>()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const balanceQuery = useGetV1FriendsByPersonIdBalance(personId ?? "")
  const { open: openExpenseEditor } = useExpenseEditor()
  const { open: openSettleUp } = useSettleUp()
  const remindMutation = usePostV1Reminders()
  const deleteFriend = useDeleteV1FriendsByPersonId()
  const [editOpen, setEditOpen] = useState(false)
  const [removeOpen, setRemoveOpen] = useState(false)
  const [removeError, setRemoveError] = useState<string | null>(null)

  const body = successData(balanceQuery.data?.data)

  if (!personId) {
    return (
      <div className="py-10">
        <EmptyState
          action={
            <Button render={<Link to="/app/friends" />} variant="outline">
              Back to friends
            </Button>
          }
          description="Pick a friend from your list."
          icon={UserRound}
          title="No friend selected"
        />
      </div>
    )
  }

  if (balanceQuery.isPending) {
    return (
      <div className="py-6 lg:py-8">
        <Skeleton className="h-4 w-24" />
        <div className="mt-4 flex items-center gap-4">
          <Skeleton className="size-11 rounded-full" />
          <div className="space-y-2">
            <Skeleton className="h-6 w-40" />
            <Skeleton className="h-4 w-32" />
          </div>
        </div>
        <Skeleton className="mt-6 h-48 w-full rounded-[10px]" />
      </div>
    )
  }

  if (!body) {
    return (
      <div className="py-10">
        <EmptyState
          action={
            <Button render={<Link to="/app/friends" />} variant="outline">
              Back to friends
            </Button>
          }
          description="You may have removed them, or they are not in your friends list."
          icon={UserRound}
          title="Friend not found"
        />
      </div>
    )
  }

  const person = body.person
  const active = outstandingBalances(body.balances)
  const lines = friendBalanceLines(body)
  const firstName = person.name.split(" ")[0] ?? person.name

  const remind = async () => {
    try {
      await remindMutation.mutateAsync({ data: { person_id: person.id } })
      await queryClient.invalidateQueries()
      toast.success(`Reminder sent to ${person.name}.`)
    } catch (error) {
      toast.error(errorMessage(error))
    }
  }

  const remove = async () => {
    setRemoveError(null)
    try {
      await deleteFriend.mutateAsync({ personId: person.id })
      await queryClient.invalidateQueries()
      toast.success(`Removed ${person.name}.`)
      setRemoveOpen(false)
      void navigate("/app/friends", { replace: true })
    } catch (error) {
      setRemoveError(errorMessage(error))
    }
  }

  return (
    <div className="py-5 lg:py-8">
      <Link
        className="inline-flex items-center gap-1.5 text-muted-foreground text-sm transition-colors hover:text-foreground"
        to="/app/friends"
      >
        <ArrowLeft className="size-4" />
        Friends
      </Link>

      <header className="mt-4 flex flex-col gap-4 lg:flex-row lg:items-start lg:justify-between">
        <div className="flex min-w-0 items-start gap-4">
          <PersonAvatar
            id={person.id}
            isPlaceholder={person.is_placeholder}
            name={person.name}
            size="lg"
          />
          <div className="min-w-0">
            <h1 className="truncate font-heading font-semibold text-3xl tracking-tight">
              {person.name}
            </h1>
            <p className="text-muted-foreground text-sm">
              {person.email ?? "Not signed up yet"}
            </p>
            <div className="mt-2 flex flex-col gap-0.5">
              {active.length === 0 ? (
                <span className="text-muted-foreground text-sm">
                  You are settled up.
                </span>
              ) : (
                active.map((balance) => (
                  <BalanceLabel
                    amountMinor={balance.amount_minor}
                    currency={balance.currency}
                    key={balance.currency}
                  />
                ))
              )}
            </div>
          </div>
        </div>

        <div className="flex flex-wrap items-center gap-2">
          <Button onClick={() => openExpenseEditor({ personIds: [person.id] })}>
            <CalendarPlus />
            Add expense
          </Button>
          <Button
            onClick={() => openSettleUp({ personId: person.id })}
            variant="outline"
          >
            <HandCoins />
            Settle up
          </Button>
          <Button
            disabled={remindMutation.isPending}
            onClick={() => void remind()}
            variant="outline"
          >
            <BellRing />
            {remindMutation.isPending ? "Sending..." : "Remind"}
          </Button>
          <DropdownMenu>
            <DropdownMenuTrigger
              render={
                <Button
                  aria-label="More actions"
                  size="icon"
                  variant="outline"
                />
              }
            >
              <MoreHorizontal />
            </DropdownMenuTrigger>
            <DropdownMenuContent align="end">
              {person.is_placeholder && (
                <DropdownMenuItem onClick={() => setEditOpen(true)}>
                  <Pencil />
                  Edit details
                </DropdownMenuItem>
              )}
              <DropdownMenuItem
                onClick={() => {
                  setRemoveError(null)
                  setRemoveOpen(true)
                }}
                variant="destructive"
              >
                <Trash2 />
                Remove friend
              </DropdownMenuItem>
            </DropdownMenuContent>
          </DropdownMenu>
        </div>
      </header>

      <div className="mt-6 grid gap-5 lg:grid-cols-[minmax(0,1fr)_320px]">
        <section className="h-fit overflow-hidden rounded-[10px] border border-border bg-card lg:order-last">
          <header className="border-border border-b border-dashed px-4 py-3">
            <h2 className="font-heading font-semibold text-base tracking-tight">
              Why this balance
            </h2>
            <p className="mt-0.5 text-muted-foreground text-xs">
              Group balances and direct expenses add up to what you share with{" "}
              {firstName}.
            </p>
          </header>
          {lines.length === 0 ? (
            <p className="px-4 py-8 text-center text-muted-foreground text-sm">
              Nothing outstanding between you.
            </p>
          ) : (
            <ul className="divide-y divide-dashed divide-border">
              {lines.map((line) => (
                <li key={line.groupId ?? "direct"}>
                  <Link
                    className="flex items-center gap-3 px-4 py-3 transition-colors hover:bg-muted/50"
                    to={
                      line.groupId
                        ? `/app/expenses?group_id=${line.groupId}&person_id=${person.id}`
                        : `/app/expenses?person_id=${person.id}`
                    }
                  >
                    <span className="min-w-0 flex-1">
                      <span className="block truncate font-medium text-sm">
                        {line.groupName ?? "Direct expenses"}
                      </span>
                      <span className="block text-muted-foreground text-xs">
                        {line.balances
                          .map((balance) =>
                            balance.amount_minor > 0 ? "owes you" : "you owe"
                          )
                          .join(" · ")}
                      </span>
                    </span>
                    <span className="flex shrink-0 flex-col items-end gap-0.5">
                      {line.balances.map((balance) => (
                        <Money
                          amountMinor={Math.abs(balance.amount_minor)}
                          className={cn(
                            "font-medium text-sm",
                            balance.amount_minor > 0 ? "text-owed" : "text-owe"
                          )}
                          currency={balance.currency}
                          key={balance.currency}
                        />
                      ))}
                    </span>
                    <ChevronRight className="size-4 shrink-0 text-muted-foreground" />
                  </Link>
                </li>
              ))}
            </ul>
          )}
        </section>

        <section>
          <div className="flex items-end justify-between gap-3">
            <h2 className="font-heading font-semibold text-xl tracking-tight">
              Shared expenses
            </h2>
            <Link
              className="text-muted-foreground text-sm underline-offset-4 hover:text-foreground hover:underline"
              to={`/app/expenses?person_id=${person.id}`}
            >
              See all
            </Link>
          </div>
          <div className="mt-3">
            <ExpenseList filters={{ person_id: person.id }} />
          </div>
        </section>
      </div>

      {person.is_placeholder && (
        <EditPersonDialog
          onOpenChange={setEditOpen}
          open={editOpen}
          person={person}
        />
      )}

      <AlertDialog
        onOpenChange={(open) => {
          setRemoveOpen(open)
          if (!open) {
            setRemoveError(null)
          }
        }}
        open={removeOpen}
      >
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>Remove {person.name}?</AlertDialogTitle>
            <AlertDialogDescription>
              This removes the friendship. Shared groups and every expense stay
              exactly where they are.
            </AlertDialogDescription>
          </AlertDialogHeader>
          {removeError && (
            <p
              className="mx-6 mb-2 rounded-lg border border-destructive/20 bg-destructive/5 px-3 py-2 text-destructive text-sm"
              role="alert"
            >
              {removeError}
            </p>
          )}
          <AlertDialogFooter>
            <AlertDialogCancel>Keep friend</AlertDialogCancel>
            <AlertDialogAction
              disabled={deleteFriend.isPending}
              onClick={() => void remove()}
              variant="destructive"
            >
              {deleteFriend.isPending ? "Removing..." : "Remove friend"}
            </AlertDialogAction>
          </AlertDialogFooter>
        </AlertDialogContent>
      </AlertDialog>
    </div>
  )
}

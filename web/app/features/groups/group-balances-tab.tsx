import { useQueryClient } from "@tanstack/react-query"
import { Bell, HandCoins } from "lucide-react"
import { useState } from "react"
import { toast } from "sonner"

import { Money } from "~/components/money"
import { PersonAvatar } from "~/components/person-avatar"
import { Button } from "~/components/ui/button"
import {
  Card,
  CardContent,
  CardDescription,
  CardHeader,
  CardTitle,
} from "~/components/ui/card"
import { Skeleton } from "~/components/ui/skeleton"
import { usePostV1Reminders } from "~/generated/api/client"
import type { GroupBalancesResponseBody } from "~/generated/api/model"
import { displayName } from "~/lib/person-name"

import {
  type CurrencyTotal,
  type DebtLine,
  memberNet,
  toDebtLines,
} from "./group-balance"
import { groupErrorMessage } from "./group-error"
import { SimplifiedTag } from "./simplified-tag"

export type GroupBalancesTabProps = {
  balances: GroupBalancesResponseBody | null
  groupId: string
  isLoading: boolean
  meId: string
  onRecordPayment: (personId: string) => void
}

function MemberBalances({ totals }: { totals: CurrencyTotal[] }) {
  if (totals.length === 0) {
    return <span className="text-muted-foreground text-sm">settled up</span>
  }

  return (
    <span className="flex flex-col items-end gap-0.5">
      {totals.map((total) => (
        <Money
          amountMinor={total.amountMinor}
          className="font-medium text-sm"
          currency={total.currency}
          key={total.currency}
        />
      ))}
    </span>
  )
}

function DebtRow({
  debt,
  meId,
  onRecordPayment,
}: {
  debt: DebtLine
  meId: string
  onRecordPayment: (personId: string) => void
}) {
  const iOwe = debt.from.id === meId
  const owesMe = debt.to.id === meId
  const counterpart = iOwe ? debt.to : debt.from

  return (
    <li className="py-2.5">
      <div className="flex items-center gap-2">
        <PersonAvatar
          id={debt.from.id}
          isPlaceholder={debt.from.is_placeholder}
          name={debt.from.name}
          size="sm"
        />
        <span className="min-w-0 flex-1 truncate text-sm">
          {iOwe ? (
            <>
              <span className="text-muted-foreground">You owe </span>
              <span className="font-medium">{displayName(debt.to, meId)}</span>
            </>
          ) : owesMe ? (
            <>
              <span className="font-medium">
                {displayName(debt.from, meId)}
              </span>
              <span className="text-muted-foreground"> owes you</span>
            </>
          ) : (
            <>
              <span className="font-medium">
                {displayName(debt.from, meId)}
              </span>
              <span className="text-muted-foreground"> owes </span>
              <span className="font-medium">{displayName(debt.to, meId)}</span>
            </>
          )}
        </span>
        <Money
          amountMinor={debt.amountMinor}
          className="font-medium text-sm"
          currency={debt.currency}
          tone={iOwe ? "owe" : owesMe ? "owed" : "muted"}
        />
      </div>
      {iOwe || owesMe ? (
        <div className="mt-1.5 flex justify-end">
          <Button
            onClick={() => onRecordPayment(counterpart.id)}
            size="xs"
            variant="outline"
          >
            <HandCoins />
            Record payment
          </Button>
        </div>
      ) : null}
    </li>
  )
}

export function GroupBalancesTab({
  balances,
  groupId,
  isLoading,
  meId,
  onRecordPayment,
}: GroupBalancesTabProps) {
  const queryClient = useQueryClient()
  const remind = usePostV1Reminders()
  const [remindingId, setRemindingId] = useState<string | null>(null)
  const members = balances?.members ?? []
  const debts = toDebtLines(balances?.debts)
  const simplified = balances?.simplified ?? true

  const owedToMe = new Set(
    debts.filter((debt) => debt.to.id === meId).map((debt) => debt.from.id)
  )

  const sendReminder = async (personId: string, name: string) => {
    setRemindingId(personId)
    try {
      await remind.mutateAsync({
        data: { group_id: groupId, person_id: personId },
      })
      await queryClient.invalidateQueries()
      toast.success(`Reminder sent to ${name}.`)
    } catch (error) {
      toast.error(groupErrorMessage(error))
    } finally {
      setRemindingId(null)
    }
  }

  if (isLoading) {
    return (
      <div className="grid gap-4 lg:grid-cols-2">
        {["members", "debts"].map((key) => (
          <div
            className="rounded-[10px] border border-border bg-card p-4"
            key={key}
          >
            <Skeleton className="h-4 w-28" />
            <div className="mt-4 space-y-3">
              <Skeleton className="h-8 w-full" />
              <Skeleton className="h-8 w-full" />
              <Skeleton className="h-8 w-2/3" />
            </div>
          </div>
        ))}
      </div>
    )
  }

  return (
    <div className="grid gap-4 lg:grid-cols-[minmax(0,1fr)_minmax(0,420px)]">
      <Card className="gap-3 py-5">
        <CardHeader>
          <CardTitle>Members</CardTitle>
          <CardDescription>
            What each person paid minus what they owe in this group.
          </CardDescription>
        </CardHeader>
        <CardContent>
          <ul className="divide-y divide-dashed divide-border">
            {members.map((member) => {
              const totals = memberNet(members, member.person.id)
              const canRemind = owedToMe.has(member.person.id)

              return (
                <li
                  className="flex flex-wrap items-center gap-x-3 gap-y-1.5 py-2.5"
                  key={member.person.id}
                >
                  <PersonAvatar
                    id={member.person.id}
                    isPlaceholder={member.person.is_placeholder}
                    name={member.person.name}
                  />
                  <div className="min-w-0 flex-1">
                    <p className="truncate font-medium text-sm">
                      {displayName(member.person, meId)}
                    </p>
                    <p className="truncate text-muted-foreground text-xs">
                      {member.person.email ??
                        (member.person.is_placeholder
                          ? "Placeholder"
                          : "Member")}
                    </p>
                  </div>
                  <MemberBalances totals={totals} />
                  {canRemind ? (
                    <Button
                      disabled={remindingId === member.person.id}
                      onClick={() => {
                        void sendReminder(
                          member.person.id,
                          displayName(member.person, meId)
                        )
                      }}
                      size="sm"
                      variant="outline"
                    >
                      <Bell />
                      Remind
                    </Button>
                  ) : null}
                </li>
              )
            })}
          </ul>
        </CardContent>
      </Card>

      <Card className="h-fit gap-3 py-5">
        <CardHeader>
          <div className="flex flex-wrap items-center gap-2">
            <CardTitle>Debts</CardTitle>
            <SimplifiedTag simplified={simplified} />
          </div>
          <CardDescription>
            {simplified
              ? "Netted across the group: the fewest payments that settle everyone."
              : "Every expense creates a debt back to whoever paid it."}
          </CardDescription>
        </CardHeader>
        <CardContent>
          {debts.length === 0 ? (
            <p className="text-muted-foreground text-sm">
              Nobody owes anybody. All settled up.
            </p>
          ) : (
            <ul className="divide-y divide-dashed divide-border">
              {debts.map((debt) => (
                <DebtRow
                  debt={debt}
                  key={`${debt.from.id}-${debt.to.id}-${debt.currency}`}
                  meId={meId}
                  onRecordPayment={onRecordPayment}
                />
              ))}
            </ul>
          )}
        </CardContent>
      </Card>
    </div>
  )
}

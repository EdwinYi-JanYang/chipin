import { ChartPie, ReceiptText, Scale, Settings2 } from "lucide-react"
import { Link, useSearchParams } from "react-router"
import { toast } from "sonner"

import { EmptyState } from "~/components/empty-state"
import { Button } from "~/components/ui/button"
import { Skeleton } from "~/components/ui/skeleton"
import { Tabs, TabsContent, TabsList, TabsTrigger } from "~/components/ui/tabs"
import { useExpenseEditor } from "~/features/expense-editor/editor-context"
import { useSettleUp } from "~/features/settle-up/settle-up-context"
import type { ShellMe } from "~/features/shell/shell-data"
import {
  useGetV1GroupsByGroupId,
  useGetV1GroupsByGroupIdBalances,
} from "~/generated/api/client"
import { memberNet, toDebtLines } from "./group-balance"
import { GroupBalanceBanner } from "./group-balance-banner"
import { GroupBalancesTab } from "./group-balances-tab"
import { GroupExpensesTab } from "./group-expenses-tab"
import { GroupHeader } from "./group-header"
import { copyToClipboard } from "./group-links"
import { GroupSettingsTab } from "./group-settings-tab"
import { GroupTotalsTab } from "./group-totals-tab"
import { useGroupArchive } from "./use-group-archive"

export type GroupTab = "expenses" | "balances" | "totals" | "settings"

export type GroupDetailProps = {
  groupId: string
  me: ShellMe
}

const TAB_VALUES: readonly GroupTab[] = [
  "expenses",
  "balances",
  "totals",
  "settings",
]

const parseTab = (value: string | null): GroupTab =>
  TAB_VALUES.find((tab) => tab === value) ?? "expenses"

function GroupDetailSkeleton() {
  return (
    <div className="py-5 lg:py-8">
      <div className="flex items-start gap-4">
        <Skeleton className="size-11 rounded-[11px]" />
        <div className="flex-1 space-y-2">
          <Skeleton className="h-3 w-24" />
          <Skeleton className="h-8 w-56" />
          <Skeleton className="h-6 w-40" />
        </div>
      </div>
      <div className="mt-6 rounded-[10px] border border-border bg-card p-5">
        <Skeleton className="h-3 w-24" />
        <Skeleton className="mt-3 h-8 w-32" />
      </div>
      <Skeleton className="mt-6 h-9 w-full max-w-md" />
      <div className="mt-6 space-y-2">
        <Skeleton className="h-14 w-full" />
        <Skeleton className="h-14 w-full" />
        <Skeleton className="h-14 w-full" />
      </div>
    </div>
  )
}

export function GroupDetail({ groupId, me }: GroupDetailProps) {
  const [searchParams, setSearchParams] = useSearchParams()
  const tab = parseTab(searchParams.get("tab"))
  const groupQuery = useGetV1GroupsByGroupId(groupId)
  const balancesQuery = useGetV1GroupsByGroupIdBalances(groupId)
  const expenseEditor = useExpenseEditor()
  const settleUp = useSettleUp()
  const { isPending: isArchiving, setArchived } = useGroupArchive(groupId)

  const group = groupQuery.data?.status === 200 ? groupQuery.data.data : null
  const balances =
    balancesQuery.data?.status === 200 ? balancesQuery.data.data : null
  const myNet = memberNet(balances?.members, me.id)
  const debts = toDebtLines(balances?.debts)

  const setTab = (next: string) => {
    const value = parseTab(next)
    const params = new URLSearchParams(searchParams)
    if (value === "expenses") {
      params.delete("tab")
    } else {
      params.set("tab", value)
    }
    setSearchParams(params, { replace: true })
  }

  const copyInvite = async () => {
    if (!group) {
      return
    }

    try {
      await copyToClipboard(group.invite_url)
      toast.success("Invite link copied.")
    } catch {
      toast.error("Could not copy the link. Open Settings to copy it.")
    }
  }

  if (groupQuery.isLoading) {
    return <GroupDetailSkeleton />
  }

  if (!group) {
    return (
      <div className="py-8">
        <EmptyState
          action={
            <Button
              nativeButton={false}
              render={<Link to="/app/groups" />}
              variant="outline"
            >
              Back to groups
            </Button>
          }
          description="It may have been deleted, or you are not a member any more."
          title="This group is not available"
        />
      </div>
    )
  }

  return (
    <div className="py-5 lg:py-8">
      <GroupHeader
        group={group}
        isArchiving={isArchiving}
        onAddExpense={() => expenseEditor.open({ groupId })}
        onArchive={() => {
          void setArchived(true)
        }}
        onCopyInvite={() => {
          void copyInvite()
        }}
        onSettleUp={() => settleUp.open({ groupId })}
        onUnarchive={() => {
          void setArchived(false)
        }}
      />

      <GroupBalanceBanner
        debts={debts}
        isLoading={balancesQuery.isLoading}
        meId={me.id}
        myNet={myNet}
        onShowBalances={() => setTab("balances")}
        simplified={balances?.simplified ?? group.simplify_debts}
      />

      <Tabs className="mt-5" onValueChange={setTab} value={tab}>
        <TabsList className="w-full sm:w-fit">
          <TabsTrigger className="text-xs sm:text-sm" value="expenses">
            <ReceiptText className="hidden sm:block" />
            Expenses
          </TabsTrigger>
          <TabsTrigger className="text-xs sm:text-sm" value="balances">
            <Scale className="hidden sm:block" />
            Balances
          </TabsTrigger>
          <TabsTrigger className="text-xs sm:text-sm" value="totals">
            <ChartPie className="hidden sm:block" />
            Totals
          </TabsTrigger>
          <TabsTrigger className="text-xs sm:text-sm" value="settings">
            <Settings2 className="hidden sm:block" />
            Settings
          </TabsTrigger>
        </TabsList>

        <TabsContent className="mt-4" value="expenses">
          <GroupExpensesTab
            groupId={groupId}
            onAddExpense={() => expenseEditor.open({ groupId })}
          />
        </TabsContent>
        <TabsContent className="mt-4" value="balances">
          <GroupBalancesTab
            balances={balances}
            groupId={groupId}
            isLoading={balancesQuery.isLoading}
            meId={me.id}
            onRecordPayment={(personId) => settleUp.open({ groupId, personId })}
          />
        </TabsContent>
        <TabsContent className="mt-4" value="totals">
          <GroupTotalsTab groupId={groupId} meId={me.id} />
        </TabsContent>
        <TabsContent className="mt-4" value="settings">
          <GroupSettingsTab group={group} meId={me.id} />
        </TabsContent>
      </Tabs>
    </div>
  )
}

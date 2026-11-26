import {
  Archive,
  Download,
  HandCoins,
  Link2,
  MoreHorizontal,
  Plus,
  Settings2,
  Undo2,
  Upload,
} from "lucide-react"
import { Link } from "react-router"

import { AvatarStack } from "~/components/avatar-stack"
import { Badge } from "~/components/ui/badge"
import { Button } from "~/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuItem,
  DropdownMenuSeparator,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import type { GroupBody } from "~/generated/api/model"
import { groupKind } from "./group-kind"
import { GroupKindIcon } from "./group-kind-icon"
import { groupExportCsvUrl, groupImportUrl } from "./group-links"

export type GroupHeaderProps = {
  group: GroupBody
  isArchiving: boolean
  onAddExpense: () => void
  onArchive: () => void
  onCopyInvite: () => void
  onSettleUp: () => void
  onUnarchive: () => void
}

export function GroupHeader({
  group,
  isArchiving,
  onAddExpense,
  onArchive,
  onCopyInvite,
  onSettleUp,
  onUnarchive,
}: GroupHeaderProps) {
  const members = group.members ?? []
  const kind = groupKind(group.kind)
  const isArchived = group.archived_at !== null

  return (
    <header className="border-border border-b border-dashed pb-5">
      <div className="flex flex-wrap items-start gap-3 sm:gap-4">
        <GroupKindIcon kind={group.kind} size="lg" />
        <div className="min-w-0 flex-1">
          <p className="font-medium text-[10px] text-muted-foreground uppercase tracking-[0.16em]">
            {kind.label} group · {group.default_currency}
          </p>
          <div className="mt-0.5 flex flex-wrap items-center gap-2">
            <h1 className="truncate font-heading font-semibold text-3xl tracking-tight sm:text-4xl">
              {group.name}
            </h1>
            {isArchived ? <Badge variant="secondary">Archived</Badge> : null}
          </div>
          <div className="mt-2 flex flex-wrap items-center gap-2 text-muted-foreground text-sm">
            <AvatarStack people={members} max={4} size="sm" />
            <span>
              {members.length} {members.length === 1 ? "person" : "people"}
            </span>
          </div>
        </div>
      </div>

      <div className="mt-4 flex flex-wrap items-center gap-2">
        <Button onClick={onAddExpense}>
          <Plus />
          Add expense
        </Button>
        <Button onClick={onSettleUp} variant="outline">
          <HandCoins />
          Settle up
        </Button>
        <DropdownMenu>
          <DropdownMenuTrigger
            render={
              <Button
                aria-label="More group actions"
                size="icon"
                variant="outline"
              />
            }
          >
            <MoreHorizontal />
          </DropdownMenuTrigger>
          <DropdownMenuContent align="start" className="w-56">
            <DropdownMenuItem render={<Link to="?tab=settings" />}>
              <Settings2 />
              Group settings
            </DropdownMenuItem>
            <DropdownMenuItem onClick={onCopyInvite}>
              <Link2 />
              Copy invite link
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            <DropdownMenuItem
              render={
                <a download href={groupExportCsvUrl(group.id)} rel="noreferrer">
                  <Download />
                  Export CSV
                </a>
              }
            />
            <DropdownMenuItem render={<Link to={groupImportUrl(group.id)} />}>
              <Upload />
              Import CSV
            </DropdownMenuItem>
            <DropdownMenuSeparator />
            {isArchived ? (
              <DropdownMenuItem disabled={isArchiving} onClick={onUnarchive}>
                <Undo2 />
                Unarchive group
              </DropdownMenuItem>
            ) : (
              <DropdownMenuItem disabled={isArchiving} onClick={onArchive}>
                <Archive />
                Archive group
              </DropdownMenuItem>
            )}
          </DropdownMenuContent>
        </DropdownMenu>
      </div>
    </header>
  )
}

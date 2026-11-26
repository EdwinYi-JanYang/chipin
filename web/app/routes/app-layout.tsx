import {
  Activity,
  ArrowLeftRight,
  ChevronsUpDown,
  HandCoins,
  KeyRound,
  LayoutDashboard,
  LogOut,
  type LucideIcon,
  Menu,
  Monitor,
  Moon,
  Plus,
  ReceiptText,
  Settings,
  Sun,
  SunMoon,
  UserRound,
  UsersRound,
} from "lucide-react"
import { useTheme } from "next-themes"
import { type ReactNode, useState } from "react"
import type { LoaderFunctionArgs } from "react-router"
import {
  data,
  Form,
  Link,
  NavLink,
  Outlet,
  useLoaderData,
  useLocation,
} from "react-router"

import { PersonAvatar } from "~/components/person-avatar"
import { ShortcutsDialog } from "~/components/shortcuts-dialog"
import { Button } from "~/components/ui/button"
import {
  DropdownMenu,
  DropdownMenuContent,
  DropdownMenuGroup,
  DropdownMenuItem,
  DropdownMenuLabel,
  DropdownMenuRadioGroup,
  DropdownMenuRadioItem,
  DropdownMenuSeparator,
  DropdownMenuSub,
  DropdownMenuSubContent,
  DropdownMenuSubTrigger,
  DropdownMenuTrigger,
} from "~/components/ui/dropdown-menu"
import { Sheet, SheetContent, SheetTitle } from "~/components/ui/sheet"
import { ExpenseDetailSheetHost } from "~/features/expense-detail/expense-detail-sheet"
import {
  ExpenseEditorProvider,
  useExpenseEditor,
} from "~/features/expense-editor/editor-context"
import { AddFriendDialog } from "~/features/people/add-friend-dialog"
import {
  SettleUpProvider,
  useSettleUp,
} from "~/features/settle-up/settle-up-context"
import { loadShellSnapshot } from "~/features/shell/loader.server"
import {
  balanceTone,
  type ShellBalance,
  type ShellData,
  type ShellFriend,
  type ShellGroup,
  type ShellMe,
  shellBalanceCaption,
} from "~/features/shell/shell-data"
import { useGotoHotkeys } from "~/features/shell/shell-hotkeys"
import { useShellData } from "~/features/shell/use-shell"
import { useHotkeys } from "~/hooks/use-hotkeys"
import { requireUser } from "~/lib/auth.server"
import { formatMoney } from "~/lib/money"
import { cn } from "~/lib/utils"

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { headers, user } = await requireUser(request)
  const snapshot = await loadShellSnapshot(request)

  return data({ me: user, snapshot }, { headers })
}

type ShellNavigationItem = {
  end?: boolean
  icon: LucideIcon
  label: string
  to: string
}

const navigation: readonly ShellNavigationItem[] = [
  { end: true, icon: LayoutDashboard, label: "Dashboard", to: "/app" },
  { icon: Activity, label: "Activity", to: "/app/activity" },
  { icon: ReceiptText, label: "All expenses", to: "/app/expenses" },
]

const mobileTabs: readonly ShellNavigationItem[] = [
  { end: true, icon: LayoutDashboard, label: "Dashboard", to: "/app" },
  { icon: UsersRound, label: "Groups", to: "/app/groups" },
  { icon: UserRound, label: "Friends", to: "/app/friends" },
  { icon: Activity, label: "Activity", to: "/app/activity" },
]

const itemClassName = (isActive: boolean) =>
  cn(
    "flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sm transition-colors",
    isActive
      ? "bg-sidebar-accent font-medium text-sidebar-accent-foreground"
      : "text-sidebar-foreground/75 hover:bg-sidebar-accent/70 hover:text-sidebar-accent-foreground"
  )

const balanceLabel = (balance: ShellBalance | null) => {
  if (!balance || balance.amountMinor === 0) {
    return "settled up"
  }

  return `${shellBalanceCaption(balance)} ${formatMoney(
    Math.abs(balance.amountMinor),
    balance.currency
  )}`
}

function BalanceDot({ balance }: { balance: ShellBalance | null }) {
  const tone = balanceTone(balance)
  const label = balanceLabel(balance)

  return (
    <span
      className="ml-auto inline-flex size-5 shrink-0 items-center justify-center"
      title={label}
    >
      <span
        aria-hidden
        className={cn(
          "size-2 rounded-full",
          tone === "owed" && "bg-owed",
          tone === "owe" && "border-2 border-owe",
          tone === "settled" && "bg-border"
        )}
      />
      <span className="sr-only">{label}</span>
    </span>
  )
}

function SidebarSection({
  children,
  title,
}: {
  children: ReactNode
  title: string
}) {
  return (
    <section className="mt-6">
      <h2 className="px-2.5 pb-1.5 font-medium text-[10px] text-muted-foreground uppercase tracking-[0.16em]">
        {title}
      </h2>
      <div className="space-y-0.5">{children}</div>
    </section>
  )
}

function SidebarGroupLink({
  group,
  onNavigate,
}: {
  group: ShellGroup
  onNavigate?: () => void
}) {
  return (
    <NavLink
      className={({ isActive }) => itemClassName(isActive)}
      onClick={onNavigate}
      to={`/app/groups/${group.id}`}
    >
      <span className="truncate">{group.name}</span>
      <BalanceDot balance={group.balance} />
    </NavLink>
  )
}

function SidebarFriendLink({
  friend,
  onNavigate,
}: {
  friend: ShellFriend
  onNavigate?: () => void
}) {
  return (
    <NavLink
      className={({ isActive }) => itemClassName(isActive)}
      onClick={onNavigate}
      to={`/app/friends/${friend.id}`}
    >
      <PersonAvatar
        id={friend.id}
        isPlaceholder={friend.isPlaceholder}
        name={friend.name}
        size="sm"
      />
      <span className="truncate">{friend.name}</span>
      <BalanceDot balance={friend.balance} />
    </NavLink>
  )
}

function SidebarActionLink({
  icon: Icon,
  label,
  onNavigate,
  to,
}: {
  icon: LucideIcon
  label: string
  onNavigate?: () => void
  to: string
}) {
  return (
    <NavLink
      className="flex items-center gap-2.5 rounded-md px-2.5 py-2 text-sidebar-foreground/60 text-sm transition-colors hover:bg-sidebar-accent/70 hover:text-sidebar-accent-foreground"
      onClick={onNavigate}
      to={to}
    >
      <Icon className="size-4" />
      {label}
    </NavLink>
  )
}

function SidebarActionButton({
  icon: Icon,
  label,
  onClick,
}: {
  icon: LucideIcon
  label: string
  onClick: () => void
}) {
  return (
    <button
      className="flex w-full items-center gap-2.5 rounded-md px-2.5 py-2 text-left text-sidebar-foreground/60 text-sm transition-colors hover:bg-sidebar-accent/70 hover:text-sidebar-accent-foreground"
      onClick={onClick}
      type="button"
    >
      <Icon className="size-4" />
      {label}
    </button>
  )
}

function AccountMenu({ me }: { me: ShellMe }) {
  const { setTheme, theme } = useTheme()

  return (
    <DropdownMenu>
      <DropdownMenuTrigger
        render={
          <button
            aria-label={`Account: ${me.name}`}
            className="flex w-full items-center gap-2.5 rounded-lg p-2 text-left transition-colors hover:bg-sidebar-accent"
            type="button"
          />
        }
      >
        <PersonAvatar id={me.id} name={me.name} />
        <span className="min-w-0 flex-1">
          <span className="block truncate font-medium text-sm">{me.name}</span>
          <span className="block truncate text-muted-foreground text-xs">
            {me.email ?? "Placeholder account"}
          </span>
        </span>
        <ChevronsUpDown className="size-4 shrink-0 text-muted-foreground" />
      </DropdownMenuTrigger>
      <DropdownMenuContent align="start" className="w-64" side="top">
        <DropdownMenuGroup>
          <DropdownMenuLabel>Account</DropdownMenuLabel>
          <DropdownMenuItem render={<Link to="/app/settings" />}>
            <Settings />
            Settings
          </DropdownMenuItem>
          <DropdownMenuItem render={<Link to="/app/settings?tab=agents" />}>
            <KeyRound />
            Agents &amp; API keys
          </DropdownMenuItem>
          <DropdownMenuItem render={<Link to="/app/settings?tab=import" />}>
            <ArrowLeftRight />
            Import &amp; export
          </DropdownMenuItem>
        </DropdownMenuGroup>
        <DropdownMenuSeparator />
        <DropdownMenuSub>
          <DropdownMenuSubTrigger>
            <SunMoon />
            Theme
          </DropdownMenuSubTrigger>
          <DropdownMenuSubContent>
            <DropdownMenuRadioGroup
              onValueChange={setTheme}
              value={theme ?? "system"}
            >
              <DropdownMenuRadioItem value="light">
                <Sun />
                Light
              </DropdownMenuRadioItem>
              <DropdownMenuRadioItem value="dark">
                <Moon />
                Dark
              </DropdownMenuRadioItem>
              <DropdownMenuRadioItem value="system">
                <Monitor />
                System
              </DropdownMenuRadioItem>
            </DropdownMenuRadioGroup>
          </DropdownMenuSubContent>
        </DropdownMenuSub>
        <DropdownMenuSeparator />
        <Form action="/auth/logout" method="post">
          <DropdownMenuItem
            render={<button className="w-full text-left" type="submit" />}
          >
            <LogOut />
            Sign out
          </DropdownMenuItem>
        </Form>
      </DropdownMenuContent>
    </DropdownMenu>
  )
}

function SidebarPanel({
  onNavigate,
  shell,
}: {
  onNavigate?: () => void
  shell: ShellData
}) {
  const { openExpenseEditor } = useExpenseEditor()
  const [addFriendOpen, setAddFriendOpen] = useState(false)

  return (
    <div className="flex h-full min-h-0 flex-col">
      <div className="flex h-16 shrink-0 items-center px-5">
        <Link
          className="flex items-center gap-2.5"
          onClick={onNavigate}
          to="/app"
        >
          <span className="flex size-8 items-center justify-center rounded-[9px] bg-primary text-primary-foreground">
            <HandCoins className="size-4" />
          </span>
          <span className="font-heading font-semibold text-[1.35rem] tracking-tight">
            ChipIn
          </span>
        </Link>
      </div>

      <div className="px-3">
        <Button
          className="w-full justify-start"
          onClick={() => {
            onNavigate?.()
            openExpenseEditor()
          }}
          size="lg"
        >
          <Plus />
          Add expense
          <kbd className="ml-auto inline-flex h-5 min-w-5 items-center justify-center rounded-sm border border-primary-foreground/25 px-1 font-mono text-[10px] text-primary-foreground/80">
            N
          </kbd>
        </Button>
      </div>

      <nav className="mt-5 flex-1 overflow-y-auto px-3 pb-4">
        <div className="space-y-0.5">
          {navigation.map((item) => (
            <NavLink
              className={({ isActive }) => itemClassName(isActive)}
              end={item.end}
              key={item.to}
              onClick={onNavigate}
              to={item.to}
            >
              <item.icon className="size-4" />
              <span>{item.label}</span>
              {item.label === "Activity" && shell.unreadCount > 0 ? (
                <span className="ml-auto inline-flex h-5 min-w-5 items-center justify-center rounded-full bg-primary px-1.5 font-medium text-[10px] text-primary-foreground">
                  {shell.unreadCount}
                </span>
              ) : null}
            </NavLink>
          ))}
        </div>

        <SidebarSection title="Groups">
          {shell.groups.map((group) => (
            <SidebarGroupLink
              group={group}
              key={group.id}
              onNavigate={onNavigate}
            />
          ))}
          <SidebarActionLink
            icon={Plus}
            label="New group"
            onNavigate={onNavigate}
            to="/app/groups/new"
          />
        </SidebarSection>

        <SidebarSection title="Friends">
          {shell.friends.map((friend) => (
            <SidebarFriendLink
              friend={friend}
              key={friend.id}
              onNavigate={onNavigate}
            />
          ))}
          <SidebarActionButton
            icon={Plus}
            label="Add friend"
            onClick={() => {
              onNavigate?.()
              setAddFriendOpen(true)
            }}
          />
        </SidebarSection>
      </nav>

      <div className="shrink-0 border-sidebar-border border-t p-3 pb-[max(0.75rem,env(safe-area-inset-bottom))]">
        <AccountMenu me={shell.me} />
      </div>

      <AddFriendDialog onOpenChange={setAddFriendOpen} open={addFriendOpen} />
    </div>
  )
}

function MobileHeader({
  onMenu,
  shell,
}: {
  onMenu: () => void
  shell: ShellData
}) {
  return (
    <header className="sticky top-0 z-20 flex h-14 shrink-0 items-center gap-2 border-border border-b bg-background/90 px-3 backdrop-blur lg:hidden">
      <Button
        aria-label="Open navigation"
        onClick={onMenu}
        size="icon-sm"
        variant="ghost"
      >
        <Menu />
      </Button>
      <Link className="flex items-center gap-2" to="/app">
        <span className="flex size-7 items-center justify-center rounded-[8px] bg-primary text-primary-foreground">
          <HandCoins className="size-3.5" />
        </span>
        <span className="font-heading font-semibold text-lg tracking-tight">
          ChipIn
        </span>
      </Link>
      <Link
        aria-label={`Account: ${shell.me.name}`}
        className="ml-auto"
        to="/app/settings"
      >
        <PersonAvatar id={shell.me.id} name={shell.me.name} size="sm" />
      </Link>
    </header>
  )
}

function MobileTabBar() {
  return (
    <nav
      aria-label="Main"
      className="fixed inset-x-0 bottom-0 z-30 border-border border-t bg-background/95 backdrop-blur lg:hidden"
    >
      <div className="mx-auto grid max-w-md grid-cols-4 px-2 pb-[env(safe-area-inset-bottom)]">
        {mobileTabs.map((tab) => (
          <NavLink
            className={({ isActive }) =>
              cn(
                "flex min-h-14 flex-col items-center justify-center gap-1 font-medium text-[10px] transition-colors",
                isActive ? "text-primary" : "text-muted-foreground"
              )
            }
            end={tab.end}
            key={tab.to}
            to={tab.to}
          >
            <tab.icon className="size-5" />
            {tab.label}
          </NavLink>
        ))}
      </div>
    </nav>
  )
}

function ShellFrame({
  children,
  shell,
}: {
  children: ReactNode
  shell: ShellData
}) {
  const [mobileOpen, setMobileOpen] = useState(false)
  const [shortcutsOpen, setShortcutsOpen] = useState(false)
  const { openExpenseEditor } = useExpenseEditor()
  const { open: openSettleUp } = useSettleUp()
  const location = useLocation()
  const pageContext = (() => {
    const group = /^\/app\/groups\/([^/]+)/.exec(location.pathname)
    if (group?.[1]) {
      return { groupId: group[1] }
    }
    const friend = /^\/app\/friends\/([^/]+)/.exec(location.pathname)
    if (friend?.[1]) {
      return { personIds: [friend[1]] }
    }
    return {}
  })()

  useGotoHotkeys(() =>
    openSettleUp({
      groupId: pageContext.groupId,
      personId: pageContext.personIds?.[0],
    })
  )

  useHotkeys({
    "?": () => setShortcutsOpen(true),
    "/": () => {
      const search = document.querySelector<HTMLInputElement>(
        "[data-search-input]"
      )
      search?.focus()
      search?.select()
    },
    n: () => openExpenseEditor(pageContext),
  })

  return (
    <div className="min-h-svh bg-background text-foreground">
      <aside className="fixed inset-y-0 left-0 z-30 hidden w-[264px] border-sidebar-border border-r bg-sidebar lg:block">
        <SidebarPanel shell={shell} />
      </aside>

      <Sheet onOpenChange={setMobileOpen} open={mobileOpen}>
        <SheetContent className="w-[280px] p-0" side="left">
          <SheetTitle className="sr-only">Navigation</SheetTitle>
          <SidebarPanel onNavigate={() => setMobileOpen(false)} shell={shell} />
        </SheetContent>
      </Sheet>

      <div className="lg:pl-[264px]">
        <div className="mx-auto flex min-h-svh w-full max-w-[1120px] flex-col">
          <MobileHeader onMenu={() => setMobileOpen(true)} shell={shell} />
          <main className="flex-1 px-4 pb-[calc(10rem+env(safe-area-inset-bottom))] sm:px-6 lg:px-10 lg:pt-2 lg:pb-12">
            {children}
          </main>
        </div>
      </div>

      <Button
        aria-label="Add expense"
        className="fixed right-4 bottom-20 z-30 size-14 rounded-full shadow-[0_12px_28px_-12px_oklch(0.45_0.09_165/0.7)] lg:hidden"
        onClick={() => openExpenseEditor()}
        size="icon-lg"
      >
        <Plus className="size-6" />
      </Button>

      <MobileTabBar />

      <ShortcutsDialog onOpenChange={setShortcutsOpen} open={shortcutsOpen} />
    </div>
  )
}

export function AppShell({
  children,
  shell,
}: {
  children: ReactNode
  shell: ShellData
}) {
  return (
    <ExpenseEditorProvider>
      <SettleUpProvider>
        <ShellFrame shell={shell}>{children}</ShellFrame>
        <ExpenseDetailSheetHost />
      </SettleUpProvider>
    </ExpenseEditorProvider>
  )
}

export type AppShellContext = {
  shell: ShellData
}

export default function AppLayout() {
  const { me, snapshot } = useLoaderData<typeof loader>()
  const shell = useShellData(
    {
      defaultCurrency: me.default_currency,
      email: me.email,
      id: me.id,
      name: me.name,
    },
    snapshot
  )

  return (
    <AppShell shell={shell}>
      <Outlet context={{ shell } satisfies AppShellContext} />
    </AppShell>
  )
}

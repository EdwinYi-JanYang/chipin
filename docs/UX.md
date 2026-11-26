# ChipIn web experience

The web app must make the three jobs people come for fast: **add an expense**, **see who owes
whom**, and **settle up**. Everything else supports those.

## Visual direction: "receipt paper"

Warm, calm, precise. It should feel like a well-made paper ledger, not a SaaS dashboard.

- Surfaces: warm off-white page (`oklch(0.985 0.006 85)`), white cards with a 1px warm border
  (`oklch(0.91 0.01 85)`), no heavy shadows (only `0 1px 0` hairlines and a soft shadow on
  floating layers). Dark mode: warm charcoal (`oklch(0.18 0.008 75)`), cards one step lighter.
- Ink: near-black warm text (`oklch(0.22 0.01 75)`), muted text `oklch(0.52 0.015 75)`.
- One accent, deep green "ledger ink" `oklch(0.45 0.09 165)` for primary actions, focus rings,
  selection.
- Money semantics, used only for balances and effects, always paired with words ("you are
  owed", "you owe") so color is never the only signal:
  - owed to you: green `oklch(0.52 0.12 160)`
  - you owe: terracotta `oklch(0.58 0.15 40)`
  - settled / not involved: muted text
- Typography (Fontsource variable packages):
  - Display and headings: **Bricolage Grotesque** (`@fontsource-variable/bricolage-grotesque`),
    tight tracking, used sparingly at 600 weight.
  - UI and body: **Geist** (`@fontsource-variable/geist`).
  - Every amount: **Geist Mono** (`@fontsource-variable/geist-mono`) with tabular numbers, so
    columns of money align. Big balance figures use Bricolage Grotesque with `tabular-nums`.
- Radius 10px cards, 8px controls, full pills for chips and avatars.
- Avatars: initials on a color derived from the person id (8 warm, accessible hues). A dashed
  outline marks a placeholder.
- Category icons: lucide icon in a 32px rounded square tinted by section.
- Motion: 150ms ease-out for hovers and sheet entry; numbers do not animate. Respect
  `prefers-reduced-motion`.
- Dates in lists: a date "stub" on the left (month abbreviation over day number), like a receipt.

## Layout

Desktop (≥ 1024px): left sidebar 264px, content max width 1120px.

Sidebar, top to bottom: ChipIn wordmark; big **Add expense** button (shortcut `N`); nav:
Dashboard, Activity (unread badge), All expenses; **Groups** section listing groups with a
small balance hint (green/terracotta dot); "New group"; **Friends** section listing friends with
balance hint; "Add friend"; bottom: account menu (settings, agents & API keys, import/export,
theme, sign out).

Mobile (< 768px): sidebar becomes a sheet behind a menu button; a floating **+** button adds an
expense; bottom tab bar with Dashboard, Groups, Friends, Activity.

## Screens

### Landing `/` (signed out)

One screen: headline ("Split costs with the people you live and travel with."), three short
proof points (no limits, self-hostable, works with your AI agent via MCP), Google sign-in button,
and a small illustration made of a stylised receipt with balance lines (pure CSS/SVG, no stock).

### Dashboard `/app`

- Header row: three figures — **You are owed**, **You owe**, **Net** — in the default currency
  (converted, marked "≈" when mixed currencies), with per-currency breakdown on hover/tap.
- **Settle up** strip: up to 5 suggestions ("You owe Sam $42.10 · Lisbon trip") each with a
  **Record payment** button that opens the payment dialog prefilled.
- Two columns: **Owes you** and **You owe**, listing people with amounts and the groups behind
  them (tap → friend page). Settled friends collapse under "Settled up (n)".
- Empty state for new people: three steps (create a group, add people, add the first expense)
  plus "Import from a Splitwise CSV".

### Group `/app/groups/:id`

- Header: emoji-less kind icon, name, member avatars, actions **Add expense**, **Settle up**,
  overflow (settings, invite link, export CSV, import CSV, archive).
- Balance banner: my position in this group ("You are owed $120.40") and the debts list
  (simplified when on, with a small "simplified" tag that explains on hover).
- Tabs: **Expenses** (default), **Balances**, **Totals**, **Settings**.
  - Expenses: grouped by month; each row: date stub, category icon, description, "Alex paid
    $84.20", and on the right my effect ("you lent $42.10" green / "you borrowed $12.00"
    terracotta / "not involved" muted). Payments render as a slim row with a hand-coins icon.
    Search box and category filter above the list. Infinite scroll with cursor.
  - Balances: every member with their net, debts list, "Remind" button on people who owe me.
  - Totals: total group spend, per-member paid vs share bars, spend by category donut, by month
    bars (recharts).
  - Settings: name, kind, currency, simplify debts switch with a one-line explanation, default
    split editor (weights per member with live percentage), members (add, remove with the
    balance rule explained), invite link (copy, rotate), danger zone (archive, delete).

### Friend `/app/friends/:id`

- Header: avatar, name, email or "Not signed up yet" for placeholders (with an "Edit details"
  action), the balance per currency, actions **Add expense**, **Settle up**, **Remind**.
- **Why this balance** card (Balance Explanation): one line per group and one for direct
  expenses, each with its amount, linking to the filtered list.
- List of shared entries (direct and group), same row design as the group page.

### Activity `/app/activity`

Feed grouped by day. Each item: actor avatar, sentence ("Sam added **Groceries** in **Home**"),
my effect, time; an agent badge ("via agent") when `via_agent`. Unread items have a left accent
bar; opening the page marks visible items read. Clicking opens the expense.

### All expenses `/app/expenses`

Search across everything with filters: text, group, person, category, date range, kind,
include deleted. Results use the same row design. Export current filter as CSV.

### Expense detail (sheet, URL `?expense=<id>` on any app page)

Right-side sheet (full screen on mobile): category icon, description, total, date, group,
"Added by Sam on Nov 20 · edited by Alex", payers and each person's share with method shown
("split by percent"), itemized lines with assignees, notes, receipt preview (image inline, PDF
link), recurrence ("repeats monthly, next on Dec 20 · Stop"), comments thread with composer,
history timeline (from `/history`), actions Edit, Delete (with undo toast that calls restore),
Duplicate.

### Expense editor (dialog, opened from anywhere)

The single most important interaction. Opens in under 100ms, keyboard-first.

1. **With**: chip input. Typing filters groups and people; choosing a group fills its members.
   Prefilled from context (group page → that group; friend page → that friend).
2. **Description** with the guessed category icon at its left (clickable to change via a
   searchable category grid).
3. **Amount** with currency select (defaults to group currency). The field accepts arithmetic
   (`12.50+8*2`) and shows the evaluated result.
4. Sentence summary: "Paid by **you** and split **equally**." Each bold token toggles an inline
   panel below (no nested modals):
   - Paid by: pick one person, or "Multiple people" with an amount per person and a live
     "$x left" indicator.
   - Split: segmented control `Equally · Exact · Percent · Shares · Adjust · Itemize`. Each
     participant row has a checkbox, avatar, name, an input matching the method, and the
     computed amount on the right, recomputed live through the same rounding as the server
     (call `POST /v1/expenses/preview`, debounced 150ms; show the server result). A footer
     shows what remains ("$3.20 left to assign" terracotta, "All assigned" green).
   - Itemize: rows of item name + amount + person toggles, plus "Tax, tip & fees" amount spread
     proportionally; the total fills itself from items + extras.
   - The group's default split prefills the method (`shares` with the weights) when set.
5. Date (defaults today, quick chips "Today", "Yesterday"), notes, receipt attach (drag and
   drop or paste an image), repeat select.
6. Save with `Ctrl/Cmd+Enter`; **Save and add another** keeps the group and payer.
   Errors show inline next to the field that caused them using the API's 422 `detail`.

### Settle up (dialog)

Shows my suggestions in context (group/friend/all). Pick one → amount prefilled (editable,
partial payments allowed), currency, date, note; "Record payment" creates it. Also a manual mode
(any payer → any receiver).

### Settings `/app/settings`

Tabs: Profile (name, default currency), Agents & API keys (agent connections with last used and
revoke; create key; copy-paste MCP config snippets for Claude Code / Claude Desktop / Cursor using
`https://<host>/mcp`; link to `/auth.md`), Import & export (Splitwise CSV import per group, full
CSV export), Recurring (list schedules, stop).

### Join `/join/:token`

Group preview card; if signed out → sign in then return. If the group has name-only
placeholders: "Are you one of these people?" choice list + "No, I'm new". Then lands on the group.

### Agent claim `/claim`

Ported from money-tracker: enter the six-digit code, see what the agent will be able to do,
confirm.

## Interaction rules

- Every mutation shows a toast; destructive ones offer **Undo** where an inverse exists.
- Optimistic updates only for comments and marking read; everything else waits for the server
  and invalidates queries (balances, group, activity) after success.
- Keyboard: `N` add expense, `S` settle up (in context), `/` focus search, `G then D/A/E`
  navigate, `Esc` closes layers. Show shortcuts in a `?` dialog.
- Loading states use skeletons shaped like the content; no spinners for page loads.
- Empty states always offer the next action.
- All money rendered by one `<Money>` component (`amount_minor`, `currency`, optional `tone`)
  using `Intl.NumberFormat` with the currency's minor exponent.
- Accessible: real buttons and labels, focus visible, color never the only signal,
  44px touch targets on mobile.

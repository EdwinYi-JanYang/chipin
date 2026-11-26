import { ArrowLeftRight, KeyRound, Repeat, UserRound } from "lucide-react"
import type { LoaderFunctionArgs } from "react-router"
import { data, useLoaderData, useSearchParams } from "react-router"

import { Tabs, TabsContent, TabsList, TabsTrigger } from "~/components/ui/tabs"
import { AgentsTab } from "~/features/settings/agents-tab"
import { ImportExportTab } from "~/features/settings/import-export-tab"
import { ProfileTab } from "~/features/settings/profile-tab"
import { RecurringTab } from "~/features/settings/recurring-tab"
import { requireUser } from "~/lib/auth.server"

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { headers, user } = await requireUser(request)

  return data(
    {
      me: user,
      origin: new URL(request.url).origin,
    },
    { headers }
  )
}

type SettingsTab = "agents" | "import" | "profile" | "recurring"

const TABS: readonly SettingsTab[] = [
  "agents",
  "import",
  "profile",
  "recurring",
]

const parseTab = (value: string | null): SettingsTab => {
  const match = TABS.find((tab) => tab === value)
  return match ?? "profile"
}

export default function SettingsRoute() {
  const { me, origin } = useLoaderData<typeof loader>()
  const [searchParams, setSearchParams] = useSearchParams()
  const activeTab = parseTab(searchParams.get("tab"))

  return (
    <div className="py-6 lg:py-8">
      <header className="max-w-2xl">
        <p className="font-medium text-[11px] text-primary uppercase tracking-[0.16em]">
          Account
        </p>
        <h1 className="mt-2 font-heading font-semibold text-4xl tracking-tight">
          Settings
        </h1>
        <p className="mt-3 text-muted-foreground leading-relaxed">
          Your name and default currency, the keys agents use, Splitwise imports
          and exports, and the expenses that repeat.
        </p>
      </header>

      <Tabs
        className="mt-8"
        onValueChange={(value) => {
          const next = new URLSearchParams(searchParams)
          if (value === "profile") {
            next.delete("tab")
          } else {
            next.set("tab", value)
          }
          setSearchParams(next, { replace: true })
        }}
        value={activeTab}
      >
        <TabsList className="grid h-auto w-full grid-cols-2 gap-1 sm:inline-flex sm:h-9 sm:w-fit">
          <TabsTrigger value="profile">
            <UserRound />
            Profile
          </TabsTrigger>
          <TabsTrigger value="agents">
            <KeyRound />
            Agents &amp; API keys
          </TabsTrigger>
          <TabsTrigger value="import">
            <ArrowLeftRight />
            Import &amp; export
          </TabsTrigger>
          <TabsTrigger value="recurring">
            <Repeat />
            Recurring
          </TabsTrigger>
        </TabsList>
        <TabsContent className="mt-6 min-w-0" value="profile">
          <ProfileTab me={me} />
        </TabsContent>
        <TabsContent className="mt-6" value="agents">
          <AgentsTab origin={origin} />
        </TabsContent>
        <TabsContent className="mt-6" value="import">
          <ImportExportTab />
        </TabsContent>
        <TabsContent className="mt-6" value="recurring">
          <RecurringTab />
        </TabsContent>
      </Tabs>
    </div>
  )
}

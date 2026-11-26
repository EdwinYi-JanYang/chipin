import { KeyRound, UserRound } from "lucide-react"
import type { LoaderFunctionArgs } from "react-router"
import { data, useLoaderData, useSearchParams } from "react-router"

import { Tabs, TabsContent, TabsList, TabsTrigger } from "~/components/ui/tabs"
import { AgentsTab } from "~/features/settings/agents-tab"
import { ProfileTab } from "~/features/settings/profile-tab"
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

export default function SettingsRoute() {
  const { me, origin } = useLoaderData<typeof loader>()
  const [searchParams, setSearchParams] = useSearchParams()
  const activeTab = searchParams.get("tab") === "agents" ? "agents" : "profile"

  return (
    <div className="py-6 lg:py-8">
      <header className="max-w-2xl">
        <p className="font-medium text-[11px] text-ink-accent uppercase tracking-[0.16em]">
          Account
        </p>
        <h1 className="mt-2 font-heading font-semibold text-4xl tracking-tight">
          Settings
        </h1>
        <p className="mt-3 text-muted-foreground leading-relaxed">
          Your name and default currency, plus the keys and MCP endpoint agents
          use to act on your behalf.
        </p>
      </header>

      <Tabs
        className="mt-8"
        onValueChange={(value) => {
          const next = new URLSearchParams(searchParams)
          if (value === "agents") {
            next.set("tab", "agents")
          } else {
            next.delete("tab")
          }
          setSearchParams(next, { replace: true })
        }}
        value={activeTab}
      >
        <TabsList>
          <TabsTrigger value="profile">
            <UserRound />
            Profile
          </TabsTrigger>
          <TabsTrigger value="agents">
            <KeyRound />
            Agents &amp; API keys
          </TabsTrigger>
        </TabsList>
        <TabsContent className="mt-6" value="profile">
          <ProfileTab me={me} />
        </TabsContent>
        <TabsContent className="mt-6" value="agents">
          <AgentsTab origin={origin} />
        </TabsContent>
      </Tabs>
    </div>
  )
}

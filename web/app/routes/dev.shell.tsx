import type { LoaderFunctionArgs } from "react-router"
import { data, useLoaderData } from "react-router"

import { Dashboard } from "~/features/dashboard/dashboard-view"
import { fixtureShellMe, getShellData } from "~/features/shell/fixtures"
import { AppShell } from "~/routes/app-layout"

export const loader = async (_args: LoaderFunctionArgs) => {
  if (process.env.NODE_ENV === "production") {
    throw new Response("Not found", { status: 404 })
  }

  const shell = await getShellData(fixtureShellMe)

  return data({ shell })
}

export default function DevShellRoute() {
  const { shell } = useLoaderData<typeof loader>()

  return (
    <AppShell shell={shell}>
      <Dashboard shell={shell} />
    </AppShell>
  )
}

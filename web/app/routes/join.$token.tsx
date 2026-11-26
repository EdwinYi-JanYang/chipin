import type { LoaderFunctionArgs } from "react-router"
import { data, redirect, useLoaderData } from "react-router"

import { JoinGroup } from "~/features/groups/join-group"
import { getOptionalUser } from "~/lib/auth.server"

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const { headers, user } = await getOptionalUser(request)

  if (!user) {
    const requestUrl = new URL(request.url)
    const returnTo = `${requestUrl.pathname}${requestUrl.search}`

    throw redirect(
      `/auth/google/start?return_to=${encodeURIComponent(returnTo)}`
    )
  }

  return data({ signedInAs: user.email ?? user.name }, { headers })
}

export default function JoinRoute() {
  const { signedInAs } = useLoaderData<typeof loader>()

  return <JoinGroup signedInAs={signedInAs} />
}

import type { LoaderFunctionArgs } from "react-router"
import { redirect } from "react-router"

import { env } from "~/lib/env.server"
import { createOAuthState } from "~/lib/oauth-state.server"
import { safeReturnToPath } from "~/lib/return-to"

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const requestUrl = new URL(request.url)

  // Local development without Google credentials: the API signs a
  // credential-less request in as the local person, so the provider round trip
  // could never complete. Send the caller straight to where they were heading
  // (the claim page, for an agent's verification link) instead.
  if (env.localAuthBypass) {
    return redirect(
      safeReturnToPath(requestUrl.searchParams.get("return_to")) ?? "/app"
    )
  }

  const { cookie, value } = await createOAuthState(
    requestUrl.searchParams.get("return_to")
  )
  const nextParams = new URLSearchParams(requestUrl.search)
  nextParams.delete("return_to")
  nextParams.set("web_state", value)
  const nextSearch = nextParams.toString()

  return redirect(
    nextSearch
      ? `/v1/auth/google/start?${nextSearch}`
      : "/v1/auth/google/start",
    {
      headers: {
        "Set-Cookie": cookie,
      },
    }
  )
}

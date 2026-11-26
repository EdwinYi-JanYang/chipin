import type { LoaderFunctionArgs } from "react-router"
import { redirect } from "react-router"

import { clearOAuthState, getOAuthState } from "~/lib/oauth-state.server"
import { clearSession, setSessionToken } from "~/lib/session.server"

export const loader = async ({ request }: LoaderFunctionArgs) => {
  const requestUrl = new URL(request.url)
  const error = requestUrl.searchParams.get("error")
  const oauthState = requestUrl.searchParams.get("state")
  const sessionToken = requestUrl.searchParams.get("sessionToken")
  const storedOAuthState = await getOAuthState(request)

  if (
    error ||
    !sessionToken ||
    !oauthState ||
    !storedOAuthState ||
    oauthState !== storedOAuthState.value
  ) {
    const headers = new Headers()
    headers.append("Set-Cookie", await clearSession(request))
    headers.append("Set-Cookie", await clearOAuthState())

    return redirect("/?error=google_auth_failed", { headers })
  }

  const headers = new Headers()
  headers.append("Set-Cookie", await setSessionToken(sessionToken))
  headers.append("Set-Cookie", await clearOAuthState())

  return redirect(storedOAuthState.returnTo ?? "/app", { headers })
}

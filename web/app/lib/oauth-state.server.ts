import { createCookie } from "react-router"

import { env } from "~/lib/env.server"
import { safeReturnToPath } from "~/lib/return-to"

const OAUTH_STATE_COOKIE_MAX_AGE_SECONDS = 10 * 60

const oauthStateCookie = createCookie("chipin_oauth_state", {
  httpOnly: true,
  maxAge: OAUTH_STATE_COOKIE_MAX_AGE_SECONDS,
  path: "/",
  sameSite: "lax",
  secrets: [env.sessionCookieSecret],
  secure: env.sessionCookieSecure,
})

export type OAuthState = {
  returnTo: string | null
  value: string
}

export const createOAuthState = async (returnTo?: string | null) => {
  const value = crypto.randomUUID()
  const safeReturnTo = safeReturnToPath(returnTo)

  return {
    returnTo: safeReturnTo,
    value,
    cookie: await oauthStateCookie.serialize({
      returnTo: safeReturnTo,
      value,
    }),
  }
}

export const getOAuthState = async (
  request: Request
): Promise<OAuthState | null> => {
  const parsed = await oauthStateCookie.parse(request.headers.get("Cookie"))

  // Cookies written before the sign-in flow carried a return path hold the
  // bare state value.
  if (typeof parsed === "string") {
    return parsed.length > 0 ? { returnTo: null, value: parsed } : null
  }

  const value = typeof parsed?.value === "string" ? parsed.value : ""
  if (value.length === 0) {
    return null
  }

  return { returnTo: safeReturnToPath(parsed?.returnTo), value }
}

export const clearOAuthState = async () =>
  oauthStateCookie.serialize("", { maxAge: 0 })

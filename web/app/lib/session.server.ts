import { createCookieSessionStorage } from "react-router"

import { env } from "~/lib/env.server"

const SESSION_KEY = "sessionToken"

const sessionStorage = createCookieSessionStorage({
  cookie: {
    httpOnly: true,
    maxAge: env.sessionCookieMaxAgeSeconds,
    name: "chipin_session",
    path: "/",
    sameSite: "lax",
    secrets: [env.sessionCookieSecret],
    secure: env.sessionCookieSecure,
  },
})

const getSession = async (request: Request) =>
  sessionStorage.getSession(request.headers.get("Cookie"))

export const getSessionToken = async (request: Request) => {
  const session = await getSession(request)
  const sessionToken = session.get(SESSION_KEY)

  return typeof sessionToken === "string" && sessionToken.length > 0
    ? sessionToken
    : null
}

export const setSessionToken = async (sessionToken: string) => {
  const session = await sessionStorage.getSession()
  session.set(SESSION_KEY, sessionToken)
  return sessionStorage.commitSession(session)
}

export const clearSession = async (request: Request) => {
  const session = await getSession(request)
  return sessionStorage.destroySession(session)
}

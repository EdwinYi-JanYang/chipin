export const USER_CODE_LENGTH = 6

export const CLAIM_ERROR_MESSAGES: Record<string, string> = {
  account_mismatch:
    "Sign in with the Google account this agent asked for, then open the link again.",
  claim_attempt_not_found:
    "This claim link is not valid. Ask the agent to start a new request.",
  claim_expired:
    "This claim request expired. Ask the agent to start a new one.",
  claimed_or_in_flight: "This request was already confirmed.",
  invalid_user_code:
    "That code is not correct. Check the code the agent gave you.",
  user_code_locked:
    "Too many incorrect codes. Ask the agent to send a fresh one.",
}

const readErrorField = (error: unknown, field: "key" | "detail") => {
  if (typeof error !== "object" || error === null) {
    return null
  }

  const data = (error as { data?: unknown }).data
  if (typeof data !== "object" || data === null) {
    return null
  }

  const value = (data as Record<string, unknown>)[field]
  return typeof value === "string" && value.length > 0 ? value : null
}

export const claimErrorMessage = (error: unknown) => {
  const key = readErrorField(error, "key")
  if (key && CLAIM_ERROR_MESSAGES[key]) {
    return CLAIM_ERROR_MESSAGES[key]
  }

  return (
    readErrorField(error, "detail") ??
    "Something went wrong confirming this request. Try again."
  )
}

export const normalizeUserCode = (value: string) =>
  value.replace(/[^0-9]/g, "").slice(0, USER_CODE_LENGTH)

export const isCompleteUserCode = (value: string) =>
  normalizeUserCode(value).length === USER_CODE_LENGTH

export const formatTimestamp = (isoTimestamp: string) => {
  const parsed = new Date(isoTimestamp)
  if (Number.isNaN(parsed.getTime())) {
    return isoTimestamp
  }

  return new Intl.DateTimeFormat("en-US", {
    dateStyle: "medium",
    timeStyle: "short",
  }).format(parsed)
}

const minutesUntil = (isoTimestamp: string, now: Date) => {
  const expiresAt = Date.parse(isoTimestamp)
  if (Number.isNaN(expiresAt)) {
    return 0
  }

  return Math.floor((expiresAt - now.getTime()) / 60_000)
}

export const claimStatusMessage = (
  claim: {
    emailMatches: boolean
    status: "pending" | "claimed" | "issued"
    userCodeExpiresAt: string
  },
  now: Date = new Date()
): string => {
  if (claim.status === "issued") {
    return "This request was already confirmed and the agent has its credential."
  }

  if (claim.status === "claimed") {
    return "Confirmed. The agent picks up its credential on its next poll."
  }

  if (!claim.emailMatches) {
    return "Sign in with the Google account this agent asked for, then open the link again."
  }

  const remainingMinutes = minutesUntil(claim.userCodeExpiresAt, now)
  if (remainingMinutes <= 0) {
    return "The code window closed. Ask the agent to send a fresh code."
  }

  const waitLabel =
    remainingMinutes === 1 ? "1 minute" : `${remainingMinutes} minutes`

  return `Enter the ${USER_CODE_LENGTH}-digit code the agent gave you. It expires in ${waitLabel}.`
}

import { ApiError } from "~/lib/orval-fetch"

export type AgentClaimStatus = "pending" | "claimed" | "issued"

export type AgentClaimView = {
  claimExpiresAt: string
  emailMatches: boolean
  loginHint: string
  registrationId: string
  registrationType: string
  signedInEmail: string
  status: AgentClaimStatus
  userCodeExpiresAt: string
}

type AgentClaimViewBody = {
  claim_expires_at: string
  email_matches: boolean
  login_hint: string
  registration_id: string
  registration_type: string
  signed_in_email: string
  status: string
  user_code_expires_at: string
}

type CompleteClaimBody = {
  registration_id: string
  status: string
}

export type AgentClaimCompletion = {
  registrationId: string
  status: AgentClaimStatus
}

const parseBody = async (response: Response): Promise<unknown> => {
  const text = await response.text()
  if (!text) {
    return {}
  }

  try {
    return JSON.parse(text)
  } catch {
    return text
  }
}

const request = async <T>(path: string, init: RequestInit = {}): Promise<T> => {
  const response = await fetch(path, { credentials: "include", ...init })
  const data = await parseBody(response)

  if (!response.ok) {
    throw new ApiError({
      data,
      headers: response.headers,
      status: response.status,
      statusText: response.statusText,
    })
  }

  return data as T
}

const claimPath = (token: string) =>
  `/v1/agent/claims/${encodeURIComponent(token)}`

export const fetchAgentClaim = async (
  token: string
): Promise<AgentClaimView> => {
  const body = await request<AgentClaimViewBody>(claimPath(token), {
    headers: { Accept: "application/json" },
  })

  return {
    claimExpiresAt: body.claim_expires_at,
    emailMatches: body.email_matches,
    loginHint: body.login_hint,
    registrationId: body.registration_id,
    registrationType: body.registration_type,
    signedInEmail: body.signed_in_email,
    status: body.status as AgentClaimStatus,
    userCodeExpiresAt: body.user_code_expires_at,
  }
}

export const completeAgentClaim = async (
  token: string,
  userCode: string
): Promise<AgentClaimCompletion> => {
  const body = await request<CompleteClaimBody>(
    `${claimPath(token)}/complete`,
    {
      body: JSON.stringify({ user_code: userCode }),
      headers: {
        Accept: "application/json",
        "Content-Type": "application/json",
      },
      method: "POST",
    }
  )

  return {
    registrationId: body.registration_id,
    status: body.status as AgentClaimStatus,
  }
}

import { useCallback, useEffect, useState } from "react"
import {
  claimErrorMessage,
  isCompleteUserCode,
  normalizeUserCode,
} from "~/features/agent-claim/agent-claim"
import {
  type AgentClaimView,
  completeAgentClaim,
  fetchAgentClaim,
} from "~/features/agent-claim/api"

export function useAgentClaim(claimAttemptToken: string) {
  const [claim, setClaim] = useState<AgentClaimView | null>(null)
  const [code, setCode] = useState("")
  const [loadError, setLoadError] = useState<string | null>(null)
  const [submitError, setSubmitError] = useState<string | null>(null)
  const [isLoading, setIsLoading] = useState(true)
  const [isSubmitting, setIsSubmitting] = useState(false)

  const load = useCallback(async () => {
    if (claimAttemptToken.length === 0) {
      setIsLoading(false)
      return
    }

    try {
      setClaim(await fetchAgentClaim(claimAttemptToken))
      setLoadError(null)
    } catch (error) {
      setLoadError(claimErrorMessage(error))
    } finally {
      setIsLoading(false)
    }
  }, [claimAttemptToken])

  useEffect(() => {
    void load()
  }, [load])

  const submit = async () => {
    if (isSubmitting) {
      return
    }

    if (!isCompleteUserCode(code)) {
      setSubmitError("Enter the 6-digit code the agent gave you.")
      return
    }

    setIsSubmitting(true)
    setSubmitError(null)

    try {
      await completeAgentClaim(claimAttemptToken, normalizeUserCode(code))
      setCode("")
      await load()
    } catch (error) {
      setSubmitError(claimErrorMessage(error))
    } finally {
      setIsSubmitting(false)
    }
  }

  return {
    claim,
    code,
    error: submitError ?? loadError,
    isLoading,
    isSubmitting,
    setCode,
    submit,
  }
}

import { describe, expect, it } from "vitest"

import {
  claimErrorMessage,
  claimStatusMessage,
  formatTimestamp,
  isCompleteUserCode,
  normalizeUserCode,
} from "./agent-claim"

const claimView = (
  overrides: Partial<{
    emailMatches: boolean
    status: "pending" | "claimed" | "issued"
    userCodeExpiresAt: string
  }> = {}
) => ({
  emailMatches: true,
  status: "pending" as const,
  userCodeExpiresAt: "2026-09-26T16:10:00Z",
  ...overrides,
})

const now = new Date("2026-09-26T16:00:00Z")

describe("normalizeUserCode", () => {
  it("keeps digits and drops separators people paste in", () => {
    expect(normalizeUserCode("123 456")).toBe("123456")
    expect(normalizeUserCode("123-456")).toBe("123456")
    expect(normalizeUserCode("12a3456")).toBe("123456")
  })

  it("caps the code at the expected length", () => {
    expect(normalizeUserCode("1234567890")).toBe("123456")
  })
})

describe("isCompleteUserCode", () => {
  it("accepts a full code, however it was typed", () => {
    expect(isCompleteUserCode("123 456")).toBe(true)
  })

  it("rejects partial and non-numeric codes", () => {
    expect(isCompleteUserCode("12345")).toBe(false)
    expect(isCompleteUserCode("12345a")).toBe(false)
    expect(isCompleteUserCode("")).toBe(false)
  })
})

describe("claimStatusMessage", () => {
  it("asks for the code while the ceremony is pending", () => {
    expect(claimStatusMessage(claimView(), now)).toBe(
      "Enter the 6-digit code the agent gave you. It expires in 10 minutes."
    )
  })

  it("uses singular minutes", () => {
    expect(
      claimStatusMessage(
        claimView({ userCodeExpiresAt: "2026-09-26T16:01:00Z" }),
        now
      )
    ).toContain("expires in 1 minute.")
  })

  it("sends the person to the requested account when it does not match", () => {
    expect(claimStatusMessage(claimView({ emailMatches: false }), now)).toBe(
      "Sign in with the Google account this agent asked for, then open the link again."
    )
  })

  it("reports a closed code window", () => {
    expect(
      claimStatusMessage(
        claimView({ userCodeExpiresAt: "2026-09-26T15:59:00Z" }),
        now
      )
    ).toBe("The code window closed. Ask the agent to send a fresh code.")
  })

  it("reports the states after confirmation", () => {
    expect(claimStatusMessage(claimView({ status: "claimed" }), now)).toContain(
      "Confirmed."
    )
    expect(claimStatusMessage(claimView({ status: "issued" }), now)).toContain(
      "already confirmed"
    )
  })
})

describe("claimErrorMessage", () => {
  it("maps API error keys to user-facing copy", () => {
    expect(claimErrorMessage({ data: { key: "invalid_user_code" } })).toBe(
      "That code is not correct. Check the code the agent gave you."
    )
    expect(claimErrorMessage({ data: { key: "user_code_locked" } })).toContain(
      "Too many incorrect codes."
    )
    expect(claimErrorMessage({ data: { key: "claim_expired" } })).toContain(
      "expired"
    )
    expect(claimErrorMessage({ data: { key: "account_mismatch" } })).toContain(
      "the Google account this agent asked for"
    )
  })

  it("falls back to the API detail and then to a generic message", () => {
    expect(claimErrorMessage({ data: { detail: "Boom" } })).toBe("Boom")
    expect(claimErrorMessage(new Error("boom"))).toBe(
      "Something went wrong confirming this request. Try again."
    )
  })
})

describe("formatTimestamp", () => {
  it("renders a readable local timestamp", () => {
    expect(formatTimestamp("2026-09-26T16:00:00Z")).not.toContain("T16")
  })

  it("passes an unparseable value through", () => {
    expect(formatTimestamp("not-a-date")).toBe("not-a-date")
  })
})

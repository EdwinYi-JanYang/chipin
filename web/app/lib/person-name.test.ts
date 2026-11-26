import { describe, expect, it } from "vitest"

import { displayName, midSentenceName } from "./person-name"

const meId = "01a21730-18ca-7bbb-8b16-a1190458f744"

describe("displayName", () => {
  it("says You for the signed-in person", () => {
    expect(displayName({ id: meId, name: "Dev User" }, meId)).toBe("You")
  })

  it("keeps other people's names", () => {
    expect(displayName({ id: "other", name: "Alex Chen" }, meId)).toBe(
      "Alex Chen"
    )
  })

  it("falls back when the person is missing or unnamed", () => {
    expect(displayName(null, meId)).toBe("Someone")
    expect(displayName(undefined, meId, "someone")).toBe("someone")
    expect(displayName({ id: "other", name: "  " }, meId)).toBe("Someone")
  })
})

describe("midSentenceName", () => {
  it("lowercases You after the first word", () => {
    expect(midSentenceName({ id: meId, name: "Dev User" }, meId)).toBe("you")
    expect(midSentenceName({ id: "other", name: "Alex Chen" }, meId)).toBe(
      "Alex Chen"
    )
    expect(midSentenceName(null, meId)).toBe("someone")
  })
})

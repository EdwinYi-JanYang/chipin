import { describe, expect, it } from "vitest"

import { pluralize } from "./plural"

describe("pluralize", () => {
  it("keeps the singular for one", () => {
    expect(pluralize(1, "share")).toBe("1 share")
    expect(pluralize(1, "person", "people")).toBe("1 person")
  })

  it("uses the plural for anything else", () => {
    expect(pluralize(2, "share")).toBe("2 shares")
    expect(pluralize(3, "person", "people")).toBe("3 people")
    expect(pluralize(0, "share")).toBe("0 shares")
    expect(pluralize(1.5, "share")).toBe("1.5 shares")
  })
})

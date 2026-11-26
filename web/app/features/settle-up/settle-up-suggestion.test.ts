import { describe, expect, it } from "vitest"

import { suggestionPhrase, suggestionSentence } from "./settle-up-suggestion"

describe("suggestionPhrase", () => {
  it("names me first when I am paying", () => {
    expect(suggestionPhrase("me", "me")).toEqual({
      afterName: "",
      beforeName: "You owe",
      iOwe: true,
    })
  })

  it("names the other person first when they are paying", () => {
    expect(suggestionPhrase("alex", "me")).toEqual({
      afterName: "owes you",
      beforeName: "",
      iOwe: false,
    })
  })
})

describe("suggestionSentence", () => {
  it("reads 'You owe <name>' when I am the payer", () => {
    expect(
      suggestionSentence({
        fromId: "me",
        meId: "me",
        otherName: "Alex Rivera",
      })
    ).toBe("You owe Alex Rivera")
  })

  it("reads '<name> owes you' when the other person is the payer", () => {
    expect(
      suggestionSentence({
        fromId: "alex",
        meId: "me",
        otherName: "Alex Rivera",
      })
    ).toBe("Alex Rivera owes you")
  })

  it("never repeats the person's name", () => {
    const sentence = suggestionSentence({
      fromId: "alex",
      meId: "me",
      otherName: "Alex Rivera",
    })

    expect(sentence.match(/Alex Rivera/g)).toHaveLength(1)
  })
})

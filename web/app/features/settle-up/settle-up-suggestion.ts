export type SuggestionPhrase = {
  afterName: string
  beforeName: string
  iOwe: boolean
}

export function suggestionPhrase(
  fromId: string,
  meId: string
): SuggestionPhrase {
  if (fromId === meId) {
    return { afterName: "", beforeName: "You owe", iOwe: true }
  }

  return { afterName: "owes you", beforeName: "", iOwe: false }
}

export function suggestionSentence(input: {
  fromId: string
  meId: string
  otherName: string
}): string {
  const phrase = suggestionPhrase(input.fromId, input.meId)
  return [phrase.beforeName, input.otherName, phrase.afterName]
    .filter((part) => part !== "")
    .join(" ")
}

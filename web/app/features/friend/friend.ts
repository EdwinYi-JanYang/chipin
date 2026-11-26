import type {
  FriendBalanceResponseBody,
  MoneyBody,
} from "~/generated/api/model"

export type FriendBalanceLine = {
  balances: MoneyBody[]
  groupId: string | null
  groupName: string | null
}

export const outstandingBalances = (
  balances: readonly MoneyBody[] | null | undefined
): MoneyBody[] =>
  (balances ?? []).filter((balance) => balance.amount_minor !== 0)

export const friendBalanceLines = (
  body: FriendBalanceResponseBody
): FriendBalanceLine[] => {
  const lines = (body.groups ?? []).map((group) => ({
    balances: outstandingBalances(group.balances),
    groupId: group.group_id,
    groupName: group.group_name,
  }))
  const direct = outstandingBalances(body.direct)

  return [
    ...lines.filter((line) => line.balances.length > 0),
    { balances: direct, groupId: null, groupName: null },
  ].filter((line) => line.balances.length > 0)
}

export const isSettledWith = (
  balances: readonly MoneyBody[] | null | undefined
) => outstandingBalances(balances).length === 0

export const owesMe = (balances: readonly MoneyBody[] | null | undefined) =>
  outstandingBalances(balances).some((balance) => balance.amount_minor > 0)

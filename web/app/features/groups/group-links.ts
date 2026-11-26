export const groupExportCsvUrl = (groupId: string): string =>
  `/v1/export/expenses.csv?group_id=${encodeURIComponent(groupId)}`

export const groupImportUrl = (groupId: string): string =>
  `/app/settings?tab=import&group=${encodeURIComponent(groupId)}`

export const copyToClipboard = async (value: string): Promise<void> => {
  await navigator.clipboard.writeText(value)
}

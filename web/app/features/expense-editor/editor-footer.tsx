import { Loader2 } from "lucide-react"

import { Button } from "~/components/ui/button"
import { DialogFooter } from "~/components/ui/dialog"

export type EditorFooterProps = {
  editing: boolean
  error: string | null
  groupName: string | null
  onSave: (mode: "close" | "another") => void
  saving: boolean
}

const saveShortcut = () =>
  typeof navigator !== "undefined" && navigator.platform.includes("Mac")
    ? "⌘"
    : "Ctrl"

export function EditorFooter({
  editing,
  error,
  groupName,
  onSave,
  saving,
}: EditorFooterProps) {
  return (
    <DialogFooter className="shrink-0 flex-row items-center justify-end gap-2 bg-card px-5 py-3 sm:px-6">
      {error ? (
        <p className="mr-auto text-destructive text-sm">{error}</p>
      ) : (
        <p className="mr-auto hidden text-muted-foreground text-xs sm:block">
          {groupName ? `${groupName} · ` : ""}
          <span className="font-mono">{saveShortcut()}</span>+Enter to save
        </p>
      )}
      {editing ? null : (
        <Button
          onClick={() => onSave("another")}
          type="button"
          variant="outline"
        >
          Save and add another
        </Button>
      )}
      <Button disabled={saving} onClick={() => onSave("close")} type="button">
        {saving ? <Loader2 className="animate-spin" /> : null}
        {editing ? "Update" : "Save"}
      </Button>
    </DialogFooter>
  )
}

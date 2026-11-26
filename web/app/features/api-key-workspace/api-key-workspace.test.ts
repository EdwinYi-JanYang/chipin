import { describe, expect, it } from "vitest"
import {
  type APIKeyCollectionSnapshot,
  APIKeyWorkspace,
  type APIKeyWorkspaceAdapter,
} from "./api-key-workspace"

const key = {
  createdAt: "2026-07-18T12:00:00Z",
  id: "key-1",
  lastUsedAt: null,
  name: "Automation",
  prefix: "cik_live_abc",
}

const collection = (
  updates: Partial<APIKeyCollectionSnapshot> = {}
): APIKeyCollectionSnapshot => ({
  error: null,
  isFetching: false,
  isLoading: false,
  keys: [key],
  ...updates,
})

const createAdapter = (
  updates: Partial<APIKeyWorkspaceAdapter> = {}
): APIKeyWorkspaceAdapter => ({
  copy: async () => {},
  create: async () => ({ id: "key-1", secret: "cik_secret" }),
  refresh: async () => {},
  rename: async () => {},
  revoke: async () => {},
  ...updates,
})

describe("APIKeyWorkspace", () => {
  it("validates and creates through the workspace interface", async () => {
    const createdNames: string[] = []
    const copiedSecrets: string[] = []
    let refreshCount = 0
    const workspace = new APIKeyWorkspace(
      createAdapter({
        copy: async (secret) => {
          copiedSecrets.push(secret)
        },
        create: async (name) => {
          createdNames.push(name)
          return { id: "key-1", secret: "cik_secret" }
        },
        refresh: async () => {
          refreshCount += 1
        },
      }),
      () => collection()
    )

    await expect(workspace.execute.create()).resolves.toEqual({})
    expect(workspace.snapshot().error).toBe("Enter a name for the API key.")

    workspace.execute.updateCreateName("  Automation  ")
    await expect(workspace.execute.create()).resolves.toEqual({
      success: "API key created.",
    })
    expect(createdNames).toEqual(["Automation"])
    expect(refreshCount).toBe(1)
    expect(workspace.snapshot()).toMatchObject({
      createName: "",
      latestReveal: { id: "key-1" },
      rows: [{ id: "key-1", lastUsedAt: null, revealedKey: "cik_secret" }],
    })

    await expect(workspace.execute.copyLatest()).resolves.toEqual({
      success: "API key copied.",
    })
    expect(copiedSecrets).toEqual(["cik_secret"])
  })

  it("serializes creates and discards a secret completed after close", async () => {
    let resolveCreate: (created: { id: string; secret: string }) => void =
      () => {}
    const createResult = new Promise<{ id: string; secret: string }>(
      (resolve) => {
        resolveCreate = resolve
      }
    )
    let createCount = 0
    let refreshCount = 0
    const workspace = new APIKeyWorkspace(
      createAdapter({
        create: async () => {
          createCount += 1
          return createResult
        },
        refresh: async () => {
          refreshCount += 1
        },
      }),
      () => collection({ keys: [] })
    )
    workspace.execute.updateCreateName("Automation")

    const firstCreate = workspace.execute.create()
    expect(workspace.snapshot()).toMatchObject({
      activeOperation: "create",
      isMutating: true,
    })
    await expect(workspace.execute.create()).resolves.toEqual({})
    expect(createCount).toBe(1)

    workspace.execute.close()
    expect(workspace.snapshot()).toMatchObject({
      createName: "",
      latestReveal: null,
    })
    resolveCreate({ id: "key-late", secret: "cik_late" })
    await expect(firstCreate).resolves.toEqual({})
    expect(workspace.snapshot()).toMatchObject({
      isMutating: false,
      latestReveal: null,
    })
    expect(refreshCount).toBe(1)
  })

  it("owns rename validation and reset", async () => {
    const renames: Array<{ id: string; name: string }> = []
    const workspace = new APIKeyWorkspace(
      createAdapter({
        rename: async (id, name) => {
          renames.push({ id, name })
        },
      }),
      () => collection()
    )
    workspace.execute.beginRename(key)
    workspace.execute.updateEditingName("   ")

    await expect(workspace.execute.rename()).resolves.toEqual({})
    expect(workspace.snapshot()).toMatchObject({
      editingKeyId: "key-1",
      error: "Enter a name for the API key.",
    })

    workspace.execute.updateEditingName("  Scheduled jobs  ")
    await expect(workspace.execute.rename()).resolves.toEqual({
      success: "API key renamed.",
    })
    expect(renames).toEqual([{ id: "key-1", name: "Scheduled jobs" }])
    expect(workspace.snapshot()).toMatchObject({
      editingKeyId: null,
      editingName: "",
    })
  })

  it("revoking a key clears its edit and revealed secret", async () => {
    const revokedIds: string[] = []
    const workspace = new APIKeyWorkspace(
      createAdapter({
        revoke: async (id) => {
          revokedIds.push(id)
        },
      }),
      () => collection()
    )
    workspace.execute.updateCreateName("Automation")
    await workspace.execute.create()
    workspace.execute.beginRename(key)

    await expect(workspace.execute.revoke("key-1")).resolves.toEqual({
      success: "API key revoked.",
    })
    expect(revokedIds).toEqual(["key-1"])
    expect(workspace.snapshot()).toMatchObject({
      editingKeyId: null,
      latestReveal: null,
      rows: [{ id: "key-1", isEditing: false, revealedKey: null }],
    })
    await expect(workspace.execute.copy("key-1")).resolves.toEqual({})
  })

  it("retains a newly revealed secret when refresh fails", async () => {
    const refreshError = new Error("refresh failed")
    const workspace = new APIKeyWorkspace(
      createAdapter({
        refresh: async () => {
          throw refreshError
        },
      }),
      () => collection()
    )
    workspace.execute.updateCreateName("Automation")

    await expect(workspace.execute.create()).resolves.toEqual({
      error: refreshError,
    })
    expect(workspace.snapshot()).toMatchObject({
      isMutating: false,
      latestReveal: { id: "key-1" },
      rows: [{ id: "key-1", revealedKey: "cik_secret" }],
    })
  })

  it("contains clipboard failures and clears disclosures on close", async () => {
    const workspace = new APIKeyWorkspace(
      createAdapter({
        copy: async () => {
          throw new Error("denied")
        },
      }),
      () => collection()
    )
    workspace.execute.updateCreateName("Automation")
    await workspace.execute.create()

    await expect(workspace.execute.copy("key-1")).resolves.toEqual({
      error: "Could not copy the API key.",
    })
    workspace.execute.close()
    expect(workspace.snapshot()).toMatchObject({
      editingKeyId: null,
      error: null,
      latestReveal: null,
      rows: [{ id: "key-1", revealedKey: null }],
    })
  })

  it("reactivates notifications after a Strict Mode lifecycle probe", () => {
    let notificationCount = 0
    const workspace = new APIKeyWorkspace(
      createAdapter(),
      () => collection(),
      () => {
        notificationCount += 1
      }
    )

    workspace.dispose()
    workspace.execute.updateCreateName("ignored")
    expect(notificationCount).toBe(0)

    workspace.activate()
    workspace.execute.updateCreateName("Automation")
    expect(notificationCount).toBe(1)
    expect(workspace.snapshot().createName).toBe("Automation")
  })
})

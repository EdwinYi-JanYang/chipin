export type APIKeySummary = {
  createdAt: string
  id: string
  lastUsedAt: string | null
  name: string
  prefix: string
}

export type APIKeyCollectionSnapshot = {
  error: string | null
  isFetching: boolean
  isLoading: boolean
  keys: APIKeySummary[]
}

export type APIKeyWorkspaceAdapter = {
  copy(secret: string): Promise<void>
  create(name: string): Promise<{ id: string; secret: string }>
  refresh(): Promise<void>
  rename(id: string, name: string): Promise<void>
  revoke(id: string): Promise<void>
}

export type APIKeyWorkspaceOutcome = {
  error?: unknown
  success?: string
}

export type APIKeyWorkspaceRow = APIKeySummary & {
  isEditing: boolean
  revealedKey: string | null
}

export type APIKeyWorkspaceSnapshot = {
  activeOperation: "create" | "rename" | "revoke" | null
  createName: string
  editingKeyId: string | null
  editingName: string
  error: string | null
  isFetching: boolean
  isLoading: boolean
  isMutating: boolean
  latestReveal: { id: string } | null
  rows: APIKeyWorkspaceRow[]
}

type APIKeyCollection = () => APIKeyCollectionSnapshot

export class APIKeyWorkspace {
  private active = true
  private activeOperation: APIKeyWorkspaceSnapshot["activeOperation"] = null
  private createName = ""
  private editingKeyId: string | null = null
  private editingName = ""
  private formError: string | null = null
  private generation = 0
  private readonly revealedKeys = new Map<string, string>()

  constructor(
    private readonly adapter: APIKeyWorkspaceAdapter,
    private readonly collection: APIKeyCollection,
    private readonly onChange: () => void = () => {}
  ) {}

  readonly execute = {
    beginRename: (key: Pick<APIKeySummary, "id" | "name">) =>
      this.beginRename(key),
    cancelRename: () => this.cancelRename(),
    close: () => this.close(),
    copy: (id: string) => this.copy(id),
    copyLatest: () => this.copyLatest(),
    create: () => this.create(),
    rename: () => this.rename(),
    revoke: (id: string) => this.revoke(id),
    updateCreateName: (value: string) => {
      this.createName = value
      this.emit()
    },
    updateEditingName: (value: string) => {
      this.editingName = value
      this.emit()
    },
  }

  snapshot(): APIKeyWorkspaceSnapshot {
    const collection = this.collection()
    const latestReveal = Array.from(this.revealedKeys.keys()).at(-1)
    return {
      activeOperation: this.activeOperation,
      createName: this.createName,
      editingKeyId: this.editingKeyId,
      editingName: this.editingName,
      error: this.formError ?? collection.error,
      isFetching: collection.isFetching,
      isLoading: collection.isLoading,
      isMutating: this.activeOperation !== null,
      latestReveal: latestReveal ? { id: latestReveal } : null,
      rows: collection.keys.map((key) => ({
        ...key,
        isEditing: this.editingKeyId === key.id,
        revealedKey: this.revealedKeys.get(key.id) ?? null,
      })),
    }
  }

  activate() {
    this.active = true
  }

  dispose() {
    this.active = false
    this.generation += 1
    this.revealedKeys.clear()
  }

  private emit() {
    if (this.active) this.onChange()
  }

  private beginRename(key: Pick<APIKeySummary, "id" | "name">) {
    if (this.activeOperation) return
    this.editingKeyId = key.id
    this.editingName = key.name
    this.formError = null
    this.emit()
  }

  private cancelRename() {
    if (this.activeOperation) return
    this.editingKeyId = null
    this.editingName = ""
    this.formError = null
    this.emit()
  }

  private close() {
    this.generation += 1
    this.createName = ""
    this.editingKeyId = null
    this.editingName = ""
    this.formError = null
    this.revealedKeys.clear()
    this.emit()
  }

  private beginOperation(
    operation: NonNullable<APIKeyWorkspaceSnapshot["activeOperation"]>
  ) {
    if (this.activeOperation) return false
    this.activeOperation = operation
    this.formError = null
    this.emit()
    return true
  }

  private finishOperation(
    operation: NonNullable<APIKeyWorkspaceSnapshot["activeOperation"]>
  ) {
    if (this.activeOperation === operation) {
      this.activeOperation = null
      this.emit()
    }
  }

  private rejectEmptyName(name: string) {
    if (name) return false
    this.formError = "Enter a name for the API key."
    this.emit()
    return true
  }

  private async create(): Promise<APIKeyWorkspaceOutcome> {
    if (this.activeOperation) return {}
    const name = this.createName.trim()
    if (this.rejectEmptyName(name) || !this.beginOperation("create")) return {}
    const generation = this.generation

    try {
      const created = await this.adapter.create(name)
      if (generation === this.generation) {
        this.revealedKeys.set(created.id, created.secret)
        this.createName = ""
        this.emit()
      }
      await this.adapter.refresh()
      return generation === this.generation
        ? { success: "API key created." }
        : {}
    } catch (error) {
      return generation === this.generation ? { error } : {}
    } finally {
      this.finishOperation("create")
    }
  }

  private async rename(): Promise<APIKeyWorkspaceOutcome> {
    if (this.activeOperation) return {}
    const id = this.editingKeyId
    const name = this.editingName.trim()
    if (!id || this.rejectEmptyName(name) || !this.beginOperation("rename")) {
      return {}
    }
    const generation = this.generation

    try {
      await this.adapter.rename(id, name)
      if (generation === this.generation) {
        this.editingKeyId = null
        this.editingName = ""
        this.emit()
      }
      await this.adapter.refresh()
      return generation === this.generation
        ? { success: "API key renamed." }
        : {}
    } catch (error) {
      return generation === this.generation ? { error } : {}
    } finally {
      this.finishOperation("rename")
    }
  }

  private async revoke(id: string): Promise<APIKeyWorkspaceOutcome> {
    if (!this.beginOperation("revoke")) return {}
    const generation = this.generation

    try {
      await this.adapter.revoke(id)
      if (generation === this.generation) {
        this.revealedKeys.delete(id)
        if (this.editingKeyId === id) {
          this.editingKeyId = null
          this.editingName = ""
        }
        this.emit()
      }
      await this.adapter.refresh()
      return generation === this.generation
        ? { success: "API key revoked." }
        : {}
    } catch (error) {
      return generation === this.generation ? { error } : {}
    } finally {
      this.finishOperation("revoke")
    }
  }

  private async copy(id: string): Promise<APIKeyWorkspaceOutcome> {
    const secret = this.revealedKeys.get(id)
    if (!secret) return {}
    const generation = this.generation

    try {
      await this.adapter.copy(secret)
      if (generation !== this.generation) return {}
      this.formError = null
      this.emit()
      return { success: "API key copied." }
    } catch {
      return generation === this.generation
        ? { error: "Could not copy the API key." }
        : {}
    }
  }

  private copyLatest() {
    const latest = Array.from(this.revealedKeys.keys()).at(-1)
    return latest ? this.copy(latest) : Promise.resolve({})
  }
}

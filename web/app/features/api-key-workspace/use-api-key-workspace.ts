import { useQuery, useQueryClient } from "@tanstack/react-query"
import { useEffect, useMemo, useReducer, useRef } from "react"

import {
  createApiKey,
  fetchApiKeys,
  renameApiKey,
  revokeApiKey,
  settingsErrorMessage,
  settingsQueryKeys,
} from "~/features/settings/api"
import {
  type APIKeyCollectionSnapshot,
  APIKeyWorkspace,
  type APIKeyWorkspaceAdapter,
} from "./api-key-workspace"

export type { APIKeyWorkspaceOutcome } from "./api-key-workspace"

export function useAPIKeyWorkspace(open: boolean) {
  const queryClient = useQueryClient()
  const isClient = typeof window !== "undefined"
  const apiKeysQuery = useQuery({
    enabled: open && isClient,
    queryFn: fetchApiKeys,
    queryKey: settingsQueryKeys.apiKeys,
    staleTime: 30_000,
  })
  const collectionRef = useRef<APIKeyCollectionSnapshot>({
    error: null,
    isFetching: false,
    isLoading: false,
    keys: [],
  })
  const [, render] = useReducer((version: number) => version + 1, 0)

  collectionRef.current = {
    error: apiKeysQuery.error ? settingsErrorMessage(apiKeysQuery.error) : null,
    isFetching: apiKeysQuery.isFetching,
    isLoading: apiKeysQuery.isLoading,
    keys: (apiKeysQuery.data ?? []).map((key) => ({
      createdAt: key.created_at,
      id: key.id,
      lastUsedAt: key.last_used_at,
      name: key.name,
      prefix: key.prefix,
    })),
  }

  const workspace = useMemo(() => {
    const adapter: APIKeyWorkspaceAdapter = {
      copy: (secret) => navigator.clipboard.writeText(secret),
      create: async (name) => {
        const created = await createApiKey(name)
        return { id: created.id, secret: created.api_key }
      },
      refresh: async () => {
        await queryClient.invalidateQueries({
          queryKey: settingsQueryKeys.apiKeys,
        })
      },
      rename: async (id, name) => {
        await renameApiKey(id, name)
      },
      revoke: async (id) => {
        await revokeApiKey(id)
      },
    }

    return new APIKeyWorkspace(adapter, () => collectionRef.current, render)
  }, [queryClient])

  useEffect(() => {
    workspace.activate()
    return () => workspace.dispose()
  }, [workspace])

  return { execute: workspace.execute, snapshot: workspace.snapshot() }
}

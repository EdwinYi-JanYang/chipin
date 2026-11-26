import { useQueryClient } from "@tanstack/react-query"
import { toast } from "sonner"

import {
  usePostV1GroupsByGroupIdArchive,
  usePostV1GroupsByGroupIdUnarchive,
} from "~/generated/api/client"

import { groupErrorMessage } from "./group-error"

export function useGroupArchive(groupId: string) {
  const queryClient = useQueryClient()
  const archiveMutation = usePostV1GroupsByGroupIdArchive()
  const unarchiveMutation = usePostV1GroupsByGroupIdUnarchive()

  const setArchived = async (archived: boolean) => {
    try {
      if (archived) {
        await archiveMutation.mutateAsync({ groupId })
      } else {
        await unarchiveMutation.mutateAsync({ groupId })
      }
      await queryClient.invalidateQueries()
      toast.success(archived ? "Group archived." : "Group unarchived.")
    } catch (error) {
      toast.error(groupErrorMessage(error))
    }
  }

  return {
    isPending: archiveMutation.isPending || unarchiveMutation.isPending,
    setArchived,
  }
}

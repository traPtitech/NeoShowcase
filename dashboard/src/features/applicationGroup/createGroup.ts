import type { ApplicationGroup } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { client, handleAPIError, revalidateMyApplicationGroups } from '/@/libs/api'
import { toast } from '/@/libs/toast'

/**
 * Creates a group owned by the user, tells the result in a toast and refetches the user's groups.
 * Resolves to undefined when the creation fails.
 */
export const createGroup = async (name: string): Promise<ApplicationGroup | undefined> => {
  try {
    const group = await client.createApplicationGroup({ name })
    toast.success('グループを作成しました')
    revalidateMyApplicationGroups()
    return group
  } catch (e) {
    handleAPIError(e, 'グループの作成に失敗しました')
  }
}

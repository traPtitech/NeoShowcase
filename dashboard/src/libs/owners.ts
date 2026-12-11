import { type Accessor, action, createOptimistic } from 'solid-js'
import type { User } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { handleAPIError } from '/@/libs/api'
import { toast } from '/@/libs/toast'

/**
 * Editing the owners of an application or a repository. Changes show at once and are undone if they fail.
 *
 * The API replaces the whole list. So changes are sent one at a time, each applied to the list the server has by
 * then: building the list from what is on screen would drop a change still on its way, or one made by somebody else.
 */
export const createOwners = (options: {
  /** 'アプリケーションオーナー' or 'リポジトリオーナー', for the messages. */
  label: string
  ownerIds: Accessor<string[]>
  /** Asks the server for the current owners of the resource on screen. */
  fetch: (id: string) => Promise<string[]>
  save: (id: string, ownerIds: string[]) => Promise<unknown>
  id: Accessor<string>
  refetch: () => Promise<void>
}) => {
  const [ownerIds, setOwnerIds] = createOptimistic(() => options.ownerIds())
  let queue: Promise<unknown> = Promise.resolve()

  const request = async (id: string, apply: (ids: string[]) => string[]) => {
    const turn = queue.then(async () => options.save(id, apply(await options.fetch(id))))
    queue = turn.catch(() => {})
    await turn
    await options.refetch()
  }
  const change = action(function* (id: string, apply: (ids: string[]) => string[]) {
    setOwnerIds(apply)
    yield request(id, apply)
  })

  const run = async (apply: (ids: string[]) => string[], verb: string) => {
    try {
      await change(options.id(), apply)
      toast.success(`${options.label}を${verb}しました`)
    } catch (e) {
      handleAPIError(e, `${options.label}の${verb}に失敗しました`)
    }
  }

  return {
    ownerIds,
    add: (user: User) => run((ids) => [...ids.filter((id) => id !== user.id), user.id], '追加'),
    remove: (user: User) => run((ids) => ids.filter((id) => id !== user.id), '削除'),
  }
}

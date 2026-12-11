import { type Accessor, createMemo, createSignal } from 'solid-js'
import type { User } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { handleAPIError } from '/@/libs/api'
import { isDeepEqual } from '/@/libs/serverForm'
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
  type Change = { id: string; apply: (ids: string[]) => string[] }
  /** Changes on their way. Shown on top of the owners, until each is either among them or has failed. */
  const [changes, setChanges] = createSignal<Change[]>([])
  const ownerIds = createMemo(
    () =>
      changes()
        .filter((c) => c.id === options.id())
        .reduce((ids, c) => c.apply(ids), options.ownerIds()),
    { equals: isDeepEqual }, // a refetch brings the same owners in a new list
  )
  let queue: Promise<unknown> = Promise.resolve()

  const run = async (apply: Change['apply'], verb: string) => {
    const change = { id: options.id(), apply }
    setChanges((all) => [...all, change])
    const turn = queue.then(async () => options.save(change.id, apply(await options.fetch(change.id))))
    queue = turn.catch(() => {})
    try {
      await turn
      toast.success(`${options.label}を${verb}しました`)
      await options.refetch()
    } catch (e) {
      handleAPIError(e, `${options.label}の${verb}に失敗しました`)
    } finally {
      setChanges((all) => all.filter((c) => c !== change))
    }
  }

  return {
    ownerIds,
    add: (user: User) => run((ids) => [...ids.filter((id) => id !== user.id), user.id], '追加'),
    remove: (user: User) => run((ids) => ids.filter((id) => id !== user.id), '削除'),
  }
}

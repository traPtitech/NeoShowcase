import { type Accessor, createContext, createMemo, type ParentComponent, useContext } from 'solid-js'
import type { Application, Repository } from '/@/api/neoshowcase/protobuf/gateway_pb'
import {
  type CommitsMap,
  getRepository,
  getRepositoryApps,
  getRepositoryCommits,
  isOwner,
  known,
  revalidateRepository,
  revalidateRepositoryApps,
} from '/@/libs/api'
import { createDeferredFetch, createLiveQuery } from '/@/libs/liveQuery'
import { keepFresh } from '/@/libs/recovery'
import { me } from '/@/libs/session'

/** Data shared by every page under `/repos/:id`. All accessors are async: read them under `<Loading>`. */
export type RepositoryData = {
  repo: Accessor<Repository>
  apps: Accessor<Application[]>
  commits: Accessor<CommitsMap>
  hasPermission: Accessor<boolean>
  /** Re-fetch the repository and its apps (quiet: content stays on screen). Settles when they are back. */
  refetch: () => Promise<void>
}

const RepositoryContext = createContext<RepositoryData>()

export const RepositoryDataProvider: ParentComponent<{ id: string }> = (props) => {
  const id = () => props.id
  const repo = createLiveQuery(id, getRepository, known.repositories)
  const apps = createLiveQuery(id, getRepositoryApps, known.repositoryApps)
  const commits = createDeferredFetch(() => getRepositoryCommits(apps().map((a) => a.commit)))
  const hasPermission = createMemo(() => isOwner(me(), repo()))
  const refetch = async () => {
    const id = props.id
    revalidateRepository(id)
    revalidateRepositoryApps(id)
    // The queries share these requests with the readers on screen. A failure is theirs to report.
    await Promise.allSettled([getRepository(id), getRepositoryApps(id)])
  }
  keepFresh(refetch)
  return <RepositoryContext value={{ repo, apps, commits, hasPermission, refetch }}>{props.children}</RepositoryContext>
}

export const useRepositoryData = () => useContext(RepositoryContext)

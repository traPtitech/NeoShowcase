import { timestampDate } from '@bufbuild/protobuf/wkt'
import { type Accessor, createContext, createMemo, type ParentComponent, useContext } from 'solid-js'
import type { Application, Build, Repository } from '/@/api/neoshowcase/protobuf/gateway_pb'
import {
  type CommitsMap,
  getApplication,
  getBuilds,
  getRepository,
  getRepositoryCommits,
  isOwner,
  revalidateApplication,
  revalidateBuilds,
} from '/@/libs/api'
import { createDeferredFetch, createLiveQuery } from '/@/libs/liveQuery'
import { me } from '/@/libs/session'

/** Data shared by every page under `/apps/:id`. All accessors are async: read them under `<Loading>`. */
export type ApplicationData = {
  app: Accessor<Application>
  repo: Accessor<Repository>
  /** Builds sorted by queued time, newest first. */
  builds: Accessor<Build[]>
  commits: Accessor<CommitsMap>
  hasPermission: Accessor<boolean>
  /** Re-fetch the application and its builds (quiet: content stays on screen). Settles when they are back. */
  refetch: () => Promise<void>
  /** Whether the last refetch failed, i.e. the data on screen may be out of date. */
  stale: Accessor<boolean>
}

const byQueuedAtDesc = (a: Build, b: Build) =>
  (b.queuedAt ? timestampDate(b.queuedAt).getTime() : 0) - (a.queuedAt ? timestampDate(a.queuedAt).getTime() : 0)

const ApplicationContext = createContext<ApplicationData>()

export const ApplicationDataProvider: ParentComponent<{ id: string }> = (props) => {
  const id = () => props.id
  const app = createLiveQuery(id, getApplication)
  const repo = createLiveQuery(() => app().repositoryId, getRepository)
  const builds = createLiveQuery(id, (id) => getBuilds(id).then((builds) => builds.toSorted(byQueuedAtDesc)))
  const commits = createDeferredFetch(() => getRepositoryCommits([app().commit, ...builds().map((b) => b.commit)]))
  const hasPermission = createMemo(() => isOwner(me(), app()))
  const refetch = async () => {
    const id = props.id
    revalidateApplication(id)
    revalidateBuilds(id)
    // The queries share these requests with the readers on screen. A failure is theirs to report.
    await Promise.allSettled([getApplication(id), getBuilds(id)])
  }
  const stale = () => app.stale() || builds.stale()
  return (
    <ApplicationContext value={{ app, repo, builds, commits, hasPermission, refetch, stale }}>
      {props.children}
    </ApplicationContext>
  )
}

export const useApplicationData = () => useContext(ApplicationContext)

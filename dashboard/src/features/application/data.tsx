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
  known,
  revalidateApplication,
  revalidateBuilds,
} from '/@/libs/api'
import { createDeferredFetch, createLiveQuery } from '/@/libs/liveQuery'
import { keepFresh } from '/@/libs/recovery'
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
}

const byQueuedAtDesc = (a: Build, b: Build) =>
  (b.queuedAt ? timestampDate(b.queuedAt).getTime() : 0) - (a.queuedAt ? timestampDate(a.queuedAt).getTime() : 0)

const ApplicationContext = createContext<ApplicationData>()

export const ApplicationDataProvider: ParentComponent<{ id: string }> = (props) => {
  const id = () => props.id
  const app = createLiveQuery(id, getApplication, known.applications)
  const repo = createLiveQuery(() => app().repositoryId, getRepository, known.repositories)
  const builds = createLiveQuery(
    id,
    (id) => getBuilds(id).then((builds) => builds.toSorted(byQueuedAtDesc)),
    known.builds,
  )
  const commits = createDeferredFetch(() => getRepositoryCommits([app().commit, ...builds().map((b) => b.commit)]))
  const hasPermission = createMemo(() => isOwner(me(), app()))
  const refetch = async () => {
    const id = props.id
    revalidateApplication(id)
    revalidateBuilds(id)
    // The queries share these requests with the readers on screen. A failure is theirs to report.
    await Promise.allSettled([getApplication(id), getBuilds(id)])
  }
  keepFresh(refetch)
  return (
    <ApplicationContext value={{ app, repo, builds, commits, hasPermission, refetch }}>
      {props.children}
    </ApplicationContext>
  )
}

export const useApplicationData = () => useContext(ApplicationContext)

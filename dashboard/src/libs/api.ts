import { createClient } from '@connectrpc/connect'
import { createConnectTransport } from '@connectrpc/connect-web'
import { query, revalidate } from '@solidjs/router'
import {
  APIService,
  type Application,
  type Build,
  GetApplicationsRequest_Scope,
  type Repository,
  type SimpleCommit,
} from '/@/api/neoshowcase/protobuf/gateway_pb'
import { watchSlowRequests } from '/@/libs/recovery'
import { toast } from '/@/libs/toast'
import { unique } from '/@/libs/unique'

const transport = createConnectTransport({
  baseUrl: '',
  useHttpGet: true,
  interceptors: [watchSlowRequests],
})
export const client = createClient(APIService, transport)

export const handleAPIError = (e: unknown, message: string) => {
  if (e instanceof Error) {
    // `e instanceof ConnectError` does not work for some reason
    toast.error(`${message}\n${e.message}`)
  } else {
    console.trace(e)
    toast.error('予期しないエラーが発生しました')
  }
}

// --- Cached queries
// `query` dedupes concurrent reads, keeps the entry alive while it is observed,
// and lets `revalidate(key)` re-run every reader. Read them inside `createMemo`.

export const getRepository = query((id: string) => client.getRepository({ repositoryId: id }), 'repository')
export const revalidateRepository = (id: string) => revalidate(getRepository.keyFor(id))

export const getRepositoryApps = query(
  (id: string) =>
    client.getApplications({ scope: GetApplicationsRequest_Scope.REPOSITORY, repositoryId: id }).then((r) => {
      learn({ apps: r.applications })
      return r.applications
    }),
  'repository-apps',
)
export const revalidateRepositoryApps = (id: string) => revalidate(getRepositoryApps.keyFor(id))

export const getApplication = query((id: string) => client.getApplication({ id }), 'application')
export const revalidateApplication = (id: string) => revalidate(getApplication.keyFor(id))

export const getBuilds = query(
  (appId: string) => client.getBuilds({ id: appId }).then((res) => res.builds),
  'application-builds',
)
export const revalidateBuilds = (appId: string) => revalidate(getBuilds.keyFor(appId))

export const getBuild = query((id: string) => client.getBuild({ buildId: id }), 'build')
export const revalidateBuild = (id: string) => revalidate(getBuild.keyFor(id))

export const getEnvVars = query((appId: string) => client.getEnvVars({ id: appId }), 'application-env-vars')
export const revalidateEnvVars = (appId: string) => revalidate(getEnvVars.keyFor(appId))

export const getUserKeys = query(() => client.getUserKeys({}).then((r) => r.keys), 'user-keys')
export const revalidateUserKeys = () => revalidate(getUserKeys.key)

export const getMCPTokens = query(() => client.getMCPTokens({}).then((r) => r.tokens), 'mcp-tokens')
export const revalidateMCPTokens = () => revalidate(getMCPTokens.key)

export const getRepositoryRefs = query(
  (repositoryId: string) => client.getRepositoryRefs({ repositoryId }).then((r) => r.refs),
  'repository-refs',
)

// --- What was seen before, to show at once when it is visited (again)

export const known = {
  applications: new Map<string, Application>(),
  repositories: new Map<string, Repository>(),
  repositoryApps: new Map<string, Application[]>(),
  builds: new Map<string, Build[]>(),
  build: new Map<string, Build>(),
}

/** Adds what a list has told. The API gives the same of a resource in a list and by itself. */
export const learn = ({ apps = [], repos = [] }: { apps?: Application[]; repos?: Repository[] }) => {
  for (const app of apps) known.applications.set(app.id, app)
  for (const repo of repos) known.repositories.set(repo.id, repo)
}

// --- Commits
// Commit metadata is immutable, so it is cached forever (including negative results)
// and fetched in batches of the hashes that are not known yet.

export type CommitsMap = Record<string, SimpleCommit | undefined>

const commitCache = new Map<string, Promise<SimpleCommit | undefined>>()

export const getRepositoryCommits = async (hashes: string[]): Promise<CommitsMap> => {
  const wanted = unique(hashes)
  const missing = wanted.filter((hash) => !commitCache.has(hash)).sort()
  if (missing.length > 0) {
    const batch = client
      .getRepositoryCommits({ hashes: missing })
      .then((res) => new Map(res.commits.map((c) => [c.hash, c])))
    for (const hash of missing) {
      commitCache.set(
        hash,
        batch.then(
          (commits) => commits.get(hash),
          (e) => {
            commitCache.delete(hash) // allow retry
            throw e
          },
        ),
      )
    }
  }
  const entries = await Promise.all(wanted.map(async (hash) => [hash, await commitCache.get(hash)] as const))
  return Object.fromEntries(entries)
}

// --- Permissions

export const isOwner = (
  me: { id: string; admin: boolean } | undefined,
  resource: Pick<Application | Repository, 'ownerIds'> | undefined,
): boolean => !!me && (me.admin || (resource?.ownerIds.includes(me.id) ?? false))

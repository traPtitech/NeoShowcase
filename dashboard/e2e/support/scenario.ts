import type { MessageInitShape } from '@bufbuild/protobuf'
import { type Client, createClient } from '@connectrpc/connect'
import { createConnectTransport } from '@connectrpc/connect-web'
import { expect } from '@playwright/test'
import {
  APIService,
  type Application,
  Application_ContainerState,
  type ApplicationConfigSchema,
  type CreateWebsiteRequestSchema,
  type Repository,
} from '/@/api/neoshowcase/protobuf/gateway_pb'
import type { Outside, RunningBuild } from './outside'

/** The header in which the auth proxy tells who the user is. */
export const userHeader = 'X-Showcase-User'

/** A readable 40-digit commit hash: `commitHash('a1')` is `a1a1a1...`. */
export const commitHash = (hexDigits: string): string => hexDigits.repeat(40).slice(0, 40)

export const minutesAgo = (n: number): Date => new Date(Date.now() - n * 60_000)

type AppOptions = {
  /** The repository to make the app from, which is made if missing. */
  repo?: Repository
  owner?: string
  config?: MessageInitShape<typeof ApplicationConfigSchema>
  websites?: MessageInitShape<typeof CreateWebsiteRequestSchema>[]
  startOnCreate?: boolean
}

/** Brings about situations, with the API and from outside. */
export class Scenario {
  readonly #api: string
  readonly #outside: Outside
  #commits = 0

  constructor(api: string, outside: Outside) {
    this.#api = api
    this.#outside = outside
  }

  /** The API as a user, also to see what came of the test. */
  as = (user: string): Client<typeof APIService> =>
    createClient(
      APIService,
      createConnectTransport({
        baseUrl: this.#api,
        interceptors: [
          (next) => (req) => {
            req.header.set(userHeader, user)
            return next(req)
          },
        ],
      }),
    )

  /** A repository with a commit "feat: initial release". */
  repository = async (
    name: string,
    { owner = 'alice', url = `https://github.com/${owner}/${name}.git` }: { owner?: string; url?: string } = {},
  ): Promise<Repository> => {
    await this.#commit(url, 'feat: initial release')
    return this.as(owner).createRepository({ name, url, auth: { auth: { case: 'none', value: {} } } })
  }

  #commit = async (url: string, message: string, hash = commitHash(`${++this.#commits}a`)): Promise<void> => {
    await this.#outside.addCommit({ hash, message })
    await this.#outside.serveRepository(url, { refs: { main: hash } })
  }

  /** Pushes a commit. NeoShowcase does not take notice by itself before long. */
  push = (repo: Repository, message: string, hash?: string): Promise<void> => this.#commit(repo.url, message, hash)

  /** An application that has not been started. */
  app = async (name: string, { owner = 'alice', repo, ...init }: AppOptions = {}): Promise<Application> =>
    this.as(owner).createApplication({
      name,
      repositoryId: (repo ?? (await this.repository(`${name}-repo`, { owner }))).id,
      refName: 'main',
      config: {
        buildConfig: { case: 'runtimeBuildpack', value: { context: '', runtimeConfig: {} } },
        autoShutdown: { enabled: false },
      },
      ...init,
    })

  /** An application whose first build is going on. */
  buildingApp = async (name: string, options: AppOptions = {}): Promise<{ app: Application; build: RunningBuild }> => {
    const app = await this.app(name, { startOnCreate: true, ...options })
    return { app, build: await this.#outside.nextBuild(app.id) }
  }

  /** An application that could not be built. */
  failedApp = async (name: string, options: AppOptions = {}): Promise<{ app: Application; build: RunningBuild }> => {
    const { app, build } = await this.buildingApp(name, options)
    await build.finish('failed')
    await this.untilFinished(build)
    return { app, build }
  }

  /** An application that has been built once and is up and running. */
  runningApp = async (
    name: string,
    { log = 'build succeeded\n', ...options }: { log?: string } & AppOptions = {},
  ): Promise<{ app: Application; repo: Repository; build: RunningBuild }> => {
    const { app, build } = await this.buildingApp(name, options)
    await build.writeLog(log)
    await build.finish('succeeded')
    await this.untilRunning(app.id, build.id)
    return { app, build, repo: await this.as('alice').getRepository({ repositoryId: app.repositoryId }) }
  }

  /** Waits until a build was deployed. */
  untilRunning = (appId: string, buildId: string): Promise<void> =>
    expect
      .poll(() => this.as('alice').getApplication({ id: appId }), { intervals: [50], timeout: 10_000 })
      .toMatchObject({ currentBuild: buildId, container: Application_ContainerState.RUNNING })

  untilFinished = (build: RunningBuild): Promise<void> =>
    expect
      .poll(async () => (await this.as('alice').getBuild({ buildId: build.id })).finishedAt?.valid, {
        intervals: [50],
        timeout: 10_000,
      })
      .toBe(true)
}

/** Every page of the dashboard, with something that is only there once its data has loaded. */
export const givenEveryPage = async (given: Scenario, outside: Outside): Promise<{ url: string; shows: string }[]> => {
  // long names are what breaks layouts
  const longName = 'an-application-with-quite-a-long-name-AndWithoutAPlaceToBreakItSomewhereOnceItGoesOn'
  const longRepo = await given.repository(`${longName}-repo`)
  await given.push(longRepo, `feat: initial release ${'of_a_long_awaited_feature_'.repeat(8)}`)
  const { app, repo, build } = await given.runningApp(longName, {
    repo: longRepo,
    websites: [
      { fqdn: 'a-long-subdomain-for-a-narrow-screen.ns.example.com', pathPrefix: '/', https: true, httpPort: 80 },
    ],
  })
  await given
    .as('alice')
    .setEnvVar({ applicationId: app.id, key: 'A_RATHER_LONG_ENVIRONMENT_VARIABLE', value: 'value' })
  await outside.writeAppLog(app.id, `a line ${'that goes on and on '.repeat(20)}`)
  const appUrl = `/apps/${app.id}`
  const repoUrl = `/repos/${repo.id}`
  return [
    { url: '/apps', shows: app.name },
    { url: '/apps/new', shows: repo.name },
    { url: `/apps/new?repositoryID=${repo.id}`, shows: 'Start Immediately' },
    { url: appUrl, shows: 'Branch Resolution' },
    { url: `${appUrl}/builds`, shows: 'feat: initial release' },
    { url: `${appUrl}/builds/${build.id}`, shows: 'Succeeded' },
    { url: `${appUrl}/settings`, shows: 'Delete Application' },
    { url: `${appUrl}/settings/build`, shows: 'Deploy Type' },
    { url: `${appUrl}/settings/urls`, shows: 'URL' },
    { url: `${appUrl}/settings/portForwarding`, shows: '使用可能なポート' },
    { url: `${appUrl}/settings/envVars`, shows: 'Environment Variables' },
    { url: `${appUrl}/settings/owners`, shows: 'オーナーは' },
    { url: repoUrl, shows: repo.url },
    { url: `${repoUrl}/settings`, shows: 'Delete Repository' },
    { url: `${repoUrl}/settings/authorization`, shows: '認証方法' },
    { url: `${repoUrl}/settings/owners`, shows: 'オーナーは' },
    { url: '/repos/new', shows: '認証方法' },
    { url: '/builds', shows: 'feat: initial release' },
    { url: '/settings', shows: 'SSH Public Keys' },
  ]
}

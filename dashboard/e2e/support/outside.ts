import { expect } from '@playwright/test'

type Remote = {
  /** Branch → commit hash. */
  refs: Record<string, string>
  /** Who can read it, if not everyone. */
  access?: { username: string; password: string } | { deployKeys: string[] }
}

/** A build that the (fake) builder is running. It goes on until it is told to finish. */
export type RunningBuild = {
  id: string
  applicationId: string
  commit: string
  writeLog: (text: string) => Promise<void>
  /** Loses the live log, as when the controller was restarted. */
  loseLog: () => Promise<void>
  /** `website`: the tar.gz that a build of a static site made. */
  finish: (status: 'succeeded' | 'failed', website?: Buffer) => Promise<void>
}

/** What happens outside of NeoShowcase: operates the fakes of `pkg/test/fakes`. */
export class Outside {
  readonly #url: string
  readonly #seenBuilds = new Set<string>()

  constructor(url: string) {
    this.#url = url
  }

  /** Publishes a repository at a URL, or changes where its branches point to (a push). */
  serveRepository = (url: string, remote: Remote) => this.#post('/git/remotes', { url, ...remote })

  addCommit = (commit: { hash: string; message: string; author?: string; date?: Date }) =>
    this.#post('/git/commits', { author: 'alice', date: new Date(), ...commit })

  /** Waits until the builder starts to run a build that has not been returned here yet. `appId`: of that app. */
  nextBuild = async (appId?: string): Promise<RunningBuild> => {
    let next: { id: string; applicationId: string; commit: string } | undefined
    await expect(async () => {
      const running: (typeof next)[] = await (await fetch(`${this.#url}/builds`)).json()
      next = running.find(
        (build) => build && !this.#seenBuilds.has(build.id) && (!appId || build.applicationId === appId),
      )
      expect(next, 'no build was started').toBeDefined()
    }).toPass({ timeout: 10_000, intervals: [50] })
    if (!next) throw new Error('unreachable')
    const { id } = next
    this.#seenBuilds.add(id)
    return {
      ...next,
      writeLog: (text) => this.#post(`/builds/${id}/log`, { text }),
      loseLog: () => this.#post(`/builds/${id}/lose-log`, {}),
      finish: (status, website) =>
        this.#post(`/builds/${id}/finish`, { status, ...(website && { website: website.toString('base64') }) }),
    }
  }

  setContainer = (
    appId: string,
    state: 'missing' | 'starting' | 'restarting' | 'running' | 'exited' | 'errored',
    message = '',
  ): Promise<void> => this.#post(`/apps/${appId}/container`, { state, message })

  writeAppLog = (appId: string, log: string, time = new Date()): Promise<void> =>
    this.#post(`/apps/${appId}/log`, { time, log })

  async #post(path: string, body: object): Promise<void> {
    const response = await fetch(this.#url + path, { method: 'POST', body: JSON.stringify(body) })
    if (!response.ok) throw new Error(`${path}: ${await response.text()}`)
  }
}

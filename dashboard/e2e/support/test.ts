import { type BrowserContext, test as base, expect, type Page } from '@playwright/test'
import { Front } from './front'
import { type NeoShowcase, startNeoShowcase } from './neoshowcase'
import { Outside } from './outside'
import { rpcAttachment } from './rpcCoverage'
import { Scenario, userHeader } from './scenario'

type Options = {
  /** The name of the user who uses the dashboard: alice, bob, or admin, who is an administrator. */
  user: string
}

type Fixtures = {
  /** Everything outside of NeoShowcase. */
  outside: Outside
  /** Brings about what is the case before the test starts. */
  given: Scenario
  /** What is between the browser and the backend. */
  front: Front
  /** Opens the dashboard as another user, in a browser of their own. */
  openAs: (user: string) => Promise<Page>
  /** Declares browser console errors that the test provokes. Any other error fails the test. */
  expectConsoleErrors: (pattern: RegExp) => void
}

type Internal = {
  neoShowcase: NeoShowcase
  watchErrors: (context: BrowserContext) => Promise<void>
  expectedErrors: RegExp[]
}

/** Every test has a backend of its own, with a database of its own: nothing is shared with other tests. */
export const test = base.extend<Options & Fixtures & Internal>({
  user: ['alice', { option: true }],

  // biome-ignore lint/correctness/noEmptyPattern: Playwright requires the destructuring
  neoShowcase: async ({}, use, testInfo) => {
    const neoShowcase = await startNeoShowcase(testInfo.parallelIndex)
    await use(neoShowcase)
    await neoShowcase.stop()
    if (testInfo.status !== testInfo.expectedStatus)
      await testInfo.attach('neoshowcase.log', { body: neoShowcase.log(), contentType: 'text/plain' })
  },

  outside: ({ neoShowcase }, use) => use(new Outside(neoShowcase.control)),
  given: ({ neoShowcase, outside }, use) => use(new Scenario(neoShowcase.api, outside)),

  front: async ({ neoShowcase }, use, testInfo) => {
    const front = new Front(neoShowcase.api)
    await front.listen()
    await use(front)
    await front.close()
    await testInfo.attach(rpcAttachment, {
      body: JSON.stringify(front.calledMethods()),
      contentType: 'application/json',
    })
  },

  baseURL: ({ front }, use) => use(front.url),
  // what the auth proxy does in production
  extraHTTPHeaders: ({ user }, use) => use({ [userHeader]: user }),

  // biome-ignore lint/correctness/noEmptyPattern: Playwright requires the destructuring
  expectedErrors: ({}, use) => use([]),
  expectConsoleErrors: ({ expectedErrors }, use) => use((pattern) => void expectedErrors.push(pattern)),

  watchErrors: async ({ expectedErrors, front }, use) => {
    const problems: string[] = []
    await use(async (context) => {
      context.on('console', (message) => {
        if (message.type() === 'error') problems.push(`console.error: ${message.text()}`)
      })
      context.on('weberror', (e) => problems.push(`uncaught error: ${e.error().stack ?? e.error().message}`))
      // web fonts and the like: tests must not depend on (or wait for) the internet
      await context.route(
        (url) => url.origin !== front.url,
        (route) => route.fulfill({ status: 200, contentType: 'text/css', body: '' }),
      )
    })
    const unexpected = problems.filter((problem) => !expectedErrors.some((pattern) => pattern.test(problem)))
    expect(unexpected, 'unexpected errors in the browser').toEqual([])
  },

  context: async ({ context, watchErrors }, use) => {
    await watchErrors(context)
    await use(context)
  },

  openAs: async ({ browser, baseURL, watchErrors }, use) => {
    const contexts: BrowserContext[] = []
    await use(async (user) => {
      const context = await browser.newContext({ baseURL, extraHTTPHeaders: { [userHeader]: user } })
      contexts.push(context)
      await watchErrors(context)
      return context.newPage()
    })
    for (const context of contexts) await context.close()
  },
})

export { expect }

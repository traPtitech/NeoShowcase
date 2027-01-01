import { expect, type Locator, type Page } from '@playwright/test'

/** How to find and operate the dashboard's controls, as far as it takes more than one Playwright call. */

export const button = (scope: Page | Locator, name: string): Locator => scope.getByRole('button', { name, exact: true })

export const field = (scope: Page | Locator, label: string): Locator =>
  scope.getByRole('textbox', { name: label, exact: true })

/** The toast saying `text` (also one that is inert behind a dialog). */
export const toast = (page: Page, text: string): Locator =>
  page.getByRole('status', { includeHidden: true }).filter({ hasText: text })

/** A tab of the page, or an entry of the settings side menu. */
export const openTab = (page: Page, name: string): Promise<void> =>
  page.locator('#root').getByRole('link', { name, exact: true }).click()

export const radio = (page: Page, group: string, option: string): Locator =>
  page.getByRole('radiogroup', { name: group, exact: true }).getByRole('radio', { name: new RegExp(`^${option}`) })

// Kobalte's inputs are visually hidden; users click the label.
const label = (scope: Locator, text: string) => scope.locator('label').filter({ hasText: new RegExp(`^${text}`) })

export const choose = async (page: Page, group: string, option: string): Promise<void> => {
  await label(page.getByRole('radiogroup', { name: group, exact: true }), option).click()
  await expect(radio(page, group, option)).toBeChecked()
}

/** The checkbox's label: click it to toggle. `checkbox` is the input, for assertions. */
export const checkboxLabel = (scope: Page | Locator, text: string): Locator =>
  scope.locator('label').filter({ hasText: new RegExp(`^${text}`) })

export const selectBranch = async (page: Page, branch: string): Promise<void> => {
  const combobox = page.getByRole('combobox', { name: 'Branch' })
  await page.getByRole('button', { name: 'Branch Show suggestions' }).click()
  await page.getByRole('option', { name: branch, exact: true }).click()
  await expect(combobox).toHaveValue(branch)
}

/** Chooses `option` in a select whose current value is `current`. */
export const select = async (scope: Page | Locator, current: string, option: string): Promise<void> => {
  const page = 'page' in scope ? scope.page() : scope
  await scope.getByRole('button').filter({ hasText: current }).click()
  await page.getByRole('option', { name: option, exact: true }).click()
}

/** The environment variable editor. Its inputs have no labels, hence the lookup by the form path in `name`. */
export class EnvVarEditor {
  readonly keys: Locator
  readonly values: Locator

  constructor(page: Page) {
    this.keys = page.locator(`input[name$='"key"]']`)
    this.values = page.locator(`input[name$='"value"]']`)
  }

  /** Types into the empty row at the end; another one appears below it. */
  async add(key: string, value: string): Promise<void> {
    await expect(this.keys.last()).toHaveValue('')
    const row = (await this.keys.count()) - 1
    await this.keys.nth(row).fill(key)
    await this.values.nth(row).fill(value)
    await expect(this.keys).toHaveCount(row + 2)
  }

  async rowOf(key: string): Promise<{ key: Locator; value: Locator }> {
    await expect.poll(() => this.currentKeys()).toContain(key)
    const row = (await this.currentKeys()).indexOf(key)
    return { key: this.keys.nth(row), value: this.values.nth(row) }
  }

  currentKeys = (): Promise<string[]> =>
    this.keys.evaluateAll((inputs) => inputs.map((input) => (input as HTMLInputElement).value))
}

/** The URL editor. Rows are numbered from 0. */
export class UrlEditor {
  readonly subdomains: Locator
  readonly pathPrefixes: Locator
  readonly httpPorts: Locator

  constructor(readonly page: Page) {
    this.subdomains = page.getByPlaceholder('subdomain')
    this.pathPrefixes = page.locator(`input[name$='"pathPrefix"]']`)
    this.httpPorts = page.locator(`input[name$='"httpPort"]']`)
  }

  /** The number of the row of a subdomain: they are sorted by URL once saved. */
  async rowOf(subdomain: string): Promise<number> {
    const current = () =>
      this.subdomains.evaluateAll((inputs) => inputs.map((input) => (input as HTMLInputElement).value))
    await expect.poll(current).toContain(subdomain)
    return (await current()).indexOf(subdomain)
  }
}

export const dialog = (page: Page): Locator => page.getByRole('dialog')

/**
 * Lets the test skip the waiting for the dashboard's polling (10 s for pages, 3 s for logs of queued builds).
 * Call it before opening the page.
 */
export const skippableTime = async (
  page: Page,
): Promise<{
  poll: () => Promise<void>
  /**
   * Polls until `assertion` holds: the backend takes its time to get there. Make the assertion with `soon` instead of
   * `expect`, so that it does not keep the next polling waiting.
   */
  eventually: (assertion: () => Promise<void>) => Promise<void>
}> => {
  await page.clock.install()
  const poll = () => page.clock.fastForward(10_000)
  const eventually = (assertion: () => Promise<void>) =>
    expect(async () => {
      await poll()
      await assertion()
    }).toPass({ timeout: 15_000, intervals: [100] })
  return { poll, eventually }
}

export const soon = expect.configure({ timeout: 500 })

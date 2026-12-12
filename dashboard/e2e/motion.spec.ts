import { expect, test } from './support/test'
import { button, openTab } from './support/ui'

/** Animations must not get in the way (AGENTS.md, "Motion"). */

test('what is closed or removed neither blocks the page nor stays', async ({ page, given }) => {
  const app = await given.app('shop')
  await page.goto(`/apps/${app.id}/settings/owners`)
  await button(page, 'Add Owners').click()
  await page.keyboard.press('Escape')
  // an inert copy fades out, through which the page can be used already
  await openTab(page, 'General')
  await expect(page).toHaveURL(/\/settings$/)
  await expect(page.locator('[data-leaving]')).toHaveCount(0)
})

test('the mark of the selected tab is on the tab of the page', async ({ page, given }) => {
  const app = await given.app('shop')
  await page.goto(`/apps/${app.id}`)
  const marked = page.locator('.indicator:visible')
  for (const name of ['Settings', 'Info', 'Build History']) {
    await openTab(page, name)
    await expect(async () => {
      const tab = await page.locator('#root').getByRole('link', { name, exact: true }).boundingBox()
      const marks = await Promise.all((await marked.all()).map((m) => m.boundingBox()))
      expect(marks).toContainEqual(tab)
    }).toPass({ timeout: 3000 })
  }
})

test('nothing jumps when the data arrives', async ({ page, given, front }) => {
  const { app } = await given.runningApp('shop')
  await page.addInitScript(() => {
    const w = window as unknown as { shift: number }
    w.shift = 0
    new PerformanceObserver((list) => {
      for (const entry of list.getEntries()) w.shift += (entry as unknown as { value: number }).value
    }).observe({ type: 'layout-shift', buffered: true })
  })
  const positions = () =>
    page.locator('h2').evaluateAll((all) => all.map((h) => Math.round(h.getBoundingClientRect().top)))
  for (const [url, ...methods] of [
    [`/apps/${app.id}/builds`, 'getApplication', 'getBuilds'],
    [`/apps/${app.id}/settings`, 'getApplication'],
    [`/apps/${app.id}/settings/owners`, 'getApplication'],
    [`/repos/${app.repositoryId}`, 'getRepository'],
    ['/settings', 'getUserKeys'],
  ] as const) {
    await test.step(url, async () => {
      const releases = methods.map((method) => front.hold(method))
      await page.goto(url)
      await expect(page.locator('.bone-text').first()).toBeVisible()
      await expect(page.locator('h2').first()).toBeVisible()
      const before = await positions()
      for (const release of releases) release()
      await expect(page.locator('.bone-text')).toHaveCount(0)
      expect(await positions()).toEqual(before)
      expect(await page.evaluate(() => (window as unknown as { shift: number }).shift)).toBeLessThan(0.02)
    })
  }
})

test('on the next visit, the skeleton is as high as what it stands for', async ({ page, given, front }) => {
  const { app } = await given.runningApp('shop')
  const top = () => page.getByRole('heading', { name: 'Latest Builds' }).evaluate((h) => h.getBoundingClientRect().top)
  await page.goto(`/apps/${app.id}`)
  await expect(page.getByText('Deploy Type')).toBeVisible()
  await expect(page.locator('.bone, .bone-text')).toHaveCount(0)
  const loaded = await top()
  // saved a moment later
  await expect.poll(() => page.evaluate(() => localStorage.getItem('block-heights'))).toContain('Branch Resolution')

  front.hold('getApplication')
  await page.reload()
  await expect(page.locator('.bone-text').first()).toBeVisible()
  expect(Math.abs((await top()) - loaded)).toBeLessThanOrEqual(1)
})

test('an app of the list is there at once, as the list has told all about it', async ({ page, given, front }) => {
  const app = await given.app('shop')
  await page.goto('/apps')
  await expect(page.getByRole('link', { name: /^shop / })).toBeVisible()
  const release = front.hold('getApplication')
  await page.getByRole('link', { name: /^shop / }).click()
  await expect(page).toHaveURL(`/apps/${app.id}`)
  await expect(page).toHaveTitle(/^shop/)
  await expect(page.getByText('Deploy Type')).toBeVisible()
  release()
})

test.describe(() => {
  test.use({ contextOptions: { reducedMotion: 'reduce' } })
  test('nothing moves for those who do not want it', async ({ page, given }) => {
    const app = await given.app('shop')
    await page.goto(`/apps/${app.id}`)
    await openTab(page, 'Settings')
    await expect(button(page, 'Delete Application')).toBeVisible()
    const moving = await page.evaluate(() =>
      document
        .getAnimations()
        .flatMap((a) =>
          a instanceof CSSTransition && Number(a.effect?.getTiming().duration) > 0 ? [a.transitionProperty] : [],
        ),
    )
    expect(moving.filter((property) => !/color|opacity/.test(property))).toEqual([])
  })
})

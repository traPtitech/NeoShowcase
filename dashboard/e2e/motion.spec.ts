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

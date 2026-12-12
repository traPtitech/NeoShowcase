import { overflowing } from './support/overflow'
import { givenEveryPage } from './support/scenario'
import { expect, test } from './support/test'

/**
 * What has to hold on every page, for every kind of user. That nothing goes wrong in the browser is checked by the
 * fixtures (support/test.ts).
 */

for (const user of ['alice', 'bob', 'admin']) {
  const role = { alice: 'their owner', bob: 'somebody else', admin: 'an administrator' }[user]

  test.describe(`as ${role}`, () => {
    test.use({ user })

    test('every page can be opened by its URL, has a title, and keeps everything in its place', async ({
      page,
      given,
      outside,
    }) => {
      test.slow()
      const pages = await givenEveryPage(given, outside)
      // not among "My Apps" for the others
      const visible = user === 'alice' ? pages : pages.filter(({ url }) => url !== '/apps')
      for (const { url, shows } of visible) {
        await test.step(url, async () => {
          await page.goto(url)
          await expect(page.locator('#root').getByText(shows).filter({ visible: true }).first()).toBeVisible()
          await expect(page).toHaveTitle(/NeoShowcase/)
          await expect(page.getByText(/An error has occurred|Failed to load/)).toHaveCount(0)
          await expect.soft.poll(() => overflowing(page), { message: url }).toEqual([])
        })
      }
    })
  })
}

test('the header shows where one is', async ({ page }) => {
  const entry = (name: string) => page.getByRole('link', { name }).getByRole('button')
  await page.goto('/apps')
  const highlighted = await entry('Apps').evaluate((e) => getComputedStyle(e).color)
  await expect(entry('Queue')).not.toHaveCSS('color', highlighted)

  await entry('Queue').click()
  await page.mouse.move(0, 500) // hovering has a color of its own
  await expect(entry('Queue')).toHaveCSS('color', highlighted)
  await expect(entry('Apps')).not.toHaveCSS('color', highlighted)

  await page.goBack()
  await expect(entry('Apps')).toHaveCSS('color', highlighted)
})

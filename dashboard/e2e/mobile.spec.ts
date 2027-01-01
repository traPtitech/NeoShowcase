import { overflowing } from './support/overflow'
import { givenEveryPage } from './support/scenario'
import { expect, test } from './support/test'
import { button, dialog, toast } from './support/ui'

/** Runs on a phone (the `mobile` project of playwright.config.ts). */

test('nothing sticks out of its place on any page', async ({ page, given, outside }) => {
  test.slow()
  for (const { url, shows } of await givenEveryPage(given, outside)) {
    await test.step(url, async () => {
      await page.goto(url)
      await expect(page.locator('#root').getByText(shows).filter({ visible: true }).first()).toBeVisible()
      await expect.soft.poll(() => overflowing(page), { message: url }).toEqual([])
    })
  }
})

test('on the go, a misbehaving app is found and restarted', async ({ page, given, front }) => {
  const { app } = await given.runningApp('shop')
  await page.goto('/')
  await page.getByRole('link', { name: /^shop / }).tap()
  await button(page, 'Restart App').tap()
  await expect(toast(page, 'アプリケーションを再起動しました')).toBeVisible()
  expect(front.requestsTo('startApplication')).toMatchObject([{ id: app.id }])
})

test('the menu leads to the other pages and closes behind itself', async ({ page, given }) => {
  await given.runningApp('shop')
  await page.goto('/')
  await button(page, 'メニュー').tap()
  await expect(dialog(page)).toBeVisible()
  await dialog(page).getByRole('link', { name: 'Queue' }).tap()
  await expect(page).toHaveURL('/builds')
  await expect(dialog(page)).toBeHidden()
  await expect(page.getByRole('link', { name: /feat: initial release/ })).toBeVisible()
})

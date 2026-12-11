import { expect, test } from '../support/test'
import { button, choose, EnvVarEditor, field, openTab, selectBranch, skippableTime, soon, toast } from '../support/ui'

test.beforeEach(({ expectConsoleErrors }) => {
  // the failed requests, as reported by the browser and by the error boundaries
  expectConsoleErrors(/status of 503|backend is down/)
})

test('when a page cannot be loaded, it says so, and comes back with a retry', async ({ page, given, front }) => {
  await given.app('shop')
  front.fail('getApplications')

  await page.goto('/apps')
  await expect(page.getByText('An error has occurred')).toBeVisible()
  await expect(page.getByText('backend is down')).toBeVisible()
  await expect(page.getByRole('link', { name: 'Queue' }), 'the header still works').toBeVisible()

  front.recover('getApplications')
  await button(page, 'Retry').click()
  await expect(page.getByRole('link', { name: /^shop / })).toBeVisible()
})

test('when all of a page is down, one retry brings all of it back', async ({ page, given, front }) => {
  // Known bug: Solid's `reset` only re-runs the failure it caught first, so every failed source takes one more click.
  test.fail()
  await given.app('shop')
  for (const method of ['getRepositories', 'getApplications'] as const) front.fail(method)
  await page.goto('/apps')
  await expect(page.getByText('An error has occurred')).toBeVisible()
  front.recover('getRepositories', 'getApplications')
  await button(page, 'Retry').click()
  await expect(page.getByRole('link', { name: /^shop / })).toBeVisible()
})

test('a broken part leaves the rest of the page usable', async ({ page, given, front }) => {
  const { app } = await given.runningApp('shop')
  front.fail('getApplicationMetrics')

  await page.goto(`/apps/${app.id}`)
  await expect(page.getByText('Failed to load')).toBeVisible()
  await expect(page.getByText('Running', { exact: true })).toBeVisible()

  front.recover('getApplicationMetrics')
  await button(page, 'Retry').click()
  await expect(page.locator('canvas')).toBeVisible()
  await expect(page.getByText('Failed to load')).toBeHidden()
  await button(page, 'Stop App').click()
  await expect(toast(page, 'アプリケーションを停止しました')).toBeVisible()
})

test('commits that could not be refreshed can be refreshed again', async ({ page, given, front }) => {
  const app = await given.app('shop')
  await page.goto(`/apps/${app.id}`)
  front.fail('refreshRepository')
  await button(page, 'Refresh Commit').click()
  await expect(toast(page, 'コミットの更新に失敗しました')).toContainText('backend is down')

  front.recover('refreshRepository')
  await button(page, 'Refresh Commit').click()
  await expect(button(page, 'Refresh Commit')).toBeDisabled()
  await expect(button(page, 'Refresh Commit')).toBeEnabled()
})

test('a failed save keeps what was typed, and succeeds later', async ({ page, given, front }) => {
  const { app } = await given.runningApp('shop')
  await page.goto(`/apps/${app.id}/settings`)
  await expect(page.getByRole('combobox', { name: 'Branch' })).toHaveValue('main')

  front.fail('updateApplication')
  await field(page, 'Application Name').fill('store')
  await button(page, 'Save').click()
  await expect(toast(page, 'アプリケーション設定の更新に失敗しました')).toContainText('backend is down')
  await expect(field(page, 'Application Name')).toHaveValue('store')
  expect(await given.as('alice').getApplication({ id: app.id })).toMatchObject({ name: 'shop' })

  front.recover('updateApplication')
  await button(page, 'Save').click()
  await expect(toast(page, 'アプリケーション設定を更新しました')).toBeVisible()
  await expect(page).toHaveTitle(/store/)
  expect(await given.as('alice').getApplication({ id: app.id })).toMatchObject({ name: 'store' })
})

test('a hiccup of the polling does not take away a page that is being read', async ({ page, given, front }) => {
  const { app } = await given.runningApp('shop')
  const { poll, eventually } = await skippableTime(page)
  await page.goto(`/apps/${app.id}/builds`)
  await expect(page.getByRole('link', { name: /feat: initial release/ })).toBeVisible()

  front.fail('getBuilds')
  const before = front.requestsTo('getBuilds').length
  await poll()
  await expect.poll(() => front.requestsTo('getBuilds').length).toBeGreaterThan(before)

  front.recover('getBuilds')
  await eventually(() => soon(page.getByRole('link', { name: /feat: initial release/ })).toBeVisible())
})

test('a slow save cannot be submitted twice', async ({ page, given, front }) => {
  const { app } = await given.runningApp('shop')
  await page.goto(`/apps/${app.id}/settings`)
  const release = front.hold('updateApplication')
  await field(page, 'Application Name').fill('store')
  await button(page, 'Save').click()
  await expect(button(page, 'Save')).toBeDisabled()
  await page.keyboard.press('Enter')
  release()
  await expect(toast(page, 'アプリケーション設定を更新しました')).toBeVisible()
  expect(front.requestsTo('updateApplication')).toHaveLength(1)
})

test('an app whose environment variables could not all be saved exists, and can be completed', async ({
  page,
  given,
  front,
}) => {
  const repo = await given.repository('shop')
  await page.goto(`/apps/new?repositoryID=${repo.id}`)
  await field(page, 'Application Name').fill('second')
  await selectBranch(page, 'main')
  await choose(page, 'Deploy Type', 'Runtime')
  await choose(page, 'Build Type', 'Buildpack')
  await new EnvVarEditor(page).add('LOG_LEVEL', 'debug')
  await button(page, 'Next').click()
  front.fail('setEnvVar')
  await button(page, 'Create Application').click()
  await expect(toast(page, '環境変数の設定に失敗しました')).toBeVisible()
  await expect(page).toHaveURL(/\/apps\/(?!new)\w+$/)

  await toast(page, '環境変数の設定に失敗しました').getByRole('link', { name: '再設定' }).click()
  await expect(page.getByRole('heading', { name: 'Environment Variables' })).toBeVisible()
})

test('a link to something that does not exist leads to an error page with a way out', async ({
  page,
  expectConsoleErrors,
}) => {
  expectConsoleErrors(/status of 404|not found/)
  await page.goto('/apps/app-gone')
  await expect(page.getByText(/not found/)).toBeVisible()
  await page.getByRole('link', { name: 'Back to Home' }).click()
  await expect(page).toHaveURL('/apps')
  await expect(page.getByText('No Apps Found')).toBeVisible()

  await page.goto('/no/such/page')
  await expect(page.getByText('Not Found')).toBeVisible()
  await openTab(page, 'Queue')
  await expect(page.getByText('No Builds')).toBeVisible()
})

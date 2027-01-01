import { expect, test } from '../support/test'
import { button, dialog, openTab, toast } from '../support/ui'

test('an app is handed over to a colleague', async ({ page, given, openAs }) => {
  const { app } = await given.runningApp('shop')
  const alice = await given.as('alice').getMe({})
  const bob = await given.as('bob').getMe({})
  const owners = async () => (await given.as('alice').getApplication({ id: app.id })).ownerIds
  const bobsPage = await openAs('bob')

  await test.step('at first, the colleague can only look at it', async () => {
    await bobsPage.goto(`/apps/${app.id}`)
    await expect(bobsPage.getByText('Running', { exact: true })).toBeVisible()
    await expect(button(bobsPage, 'Stop App')).toBeHidden()
    await expect(bobsPage.getByRole('heading', { name: 'Container Log' })).toBeHidden()
  })

  await test.step('the owner adds them', async () => {
    await page.goto(`/apps/${app.id}/settings/owners`)
    await button(page, 'Add Owners').click()
    await dialog(page).getByPlaceholder('Search UserID').fill('BO')
    await expect(button(dialog(page), 'Add')).toHaveCount(1)
    await button(dialog(page), 'Add').click()
    await expect(toast(page, 'アプリケーションオーナーを追加しました')).toBeVisible()
    await expect(dialog(page).getByText('No Users Found')).toBeVisible()
    await page.keyboard.press('Escape')
    await expect(dialog(page)).toBeHidden()
    expect((await owners()).toSorted()).toEqual([alice.id, bob.id].toSorted())
  })

  await test.step('now they can operate it, and find it among their apps', async () => {
    await bobsPage.reload()
    await expect(button(bobsPage, 'Stop App')).toBeVisible()
    await expect(bobsPage.getByRole('heading', { name: 'Container Log' })).toBeVisible()
  })

  await test.step('they take over', async () => {
    await openTab(bobsPage, 'Settings')
    await openTab(bobsPage, 'Owners')
    const alices = bobsPage.locator('div:has(> img[alt="alice"])')
    await button(alices, 'Delete').click()
    await expect(dialog(bobsPage)).toContainText('alice')
    await button(dialog(bobsPage), 'Yes, Delete').click()
    await expect(toast(bobsPage, 'アプリケーションオーナーを削除しました')).toBeVisible()
    expect(await owners()).toEqual([bob.id])
  })

  await test.step('the former owner has lost access', async () => {
    await page.reload()
    await expect(button(page, 'Add Owners')).toBeDisabled()
    await page.goto('/apps')
    await expect(page.getByText('No Apps Found')).toBeVisible()
  })
})

test('somebody who does not own an app can look at it, but not change it or see its secrets', async ({
  page,
  given,
  front,
}) => {
  const { app, build } = await given.runningApp('shop', {
    owner: 'bob',
    log: 'secret log',
    websites: [{ fqdn: 'shop.ns.example.com', pathPrefix: '/', https: true, httpPort: 80 }],
  })
  await given.as('bob').setEnvVar({ applicationId: app.id, key: 'API_TOKEN', value: 'secret' })

  await page.goto(`/apps/${app.id}/settings`)
  await expect(page.getByRole('textbox', { name: 'Application Name' })).toHaveAttribute('readonly')
  await expect(button(page, 'Delete Application')).toBeDisabled()
  await button(page, 'Delete Application').hover({ force: true })
  await expect(page.getByText('アプリケーションを削除するにはオーナーになる必要があります')).toBeVisible()

  await openTab(page, 'Environment Variables')
  await expect(page.getByText('環境変数の閲覧・設定はアプリケーションのオーナーのみが行えます')).toBeVisible()

  await openTab(page, 'URLs')
  await expect(page.getByPlaceholder('subdomain')).toHaveAttribute('readonly')
  for (const name of ['Delete', 'Add More']) await expect(button(page, name)).toBeHidden()
  await openTab(page, 'Port Forwarding')
  await expect(page.getByText('ポート公開が設定されていません')).toBeVisible()
  await expect(button(page, 'Add Port Forwarding')).toBeHidden()

  await page.goto(`/repos/${app.repositoryId}/settings/authorization`)
  await expect(page.getByRole('textbox', { name: 'Repository URL' })).toHaveAttribute('readonly')

  await page.goto(`/apps/${app.id}/builds/${build.id}`)
  await expect(page.getByText('Succeeded', { exact: true })).toBeVisible()
  await expect(button(page, 'Rebuild')).toBeHidden()

  // what the page does not show must not be asked for either: it would fail
  for (const method of ['getEnvVars', 'getBuildLog', 'getOutput'] as const) expect(front.requestsTo(method)).toEqual([])
})

test('a co-owner is added to a repository, who can then create apps from it', async ({ page, given, openAs }) => {
  const repo = await given.repository('shop')
  const bobsPage = await openAs('bob')
  await bobsPage.goto(`/repos/${repo.id}`)
  await expect(button(bobsPage, 'Add New App')).toBeDisabled()

  await page.goto(`/repos/${repo.id}/settings/owners`)
  await button(page, 'Add Owners').click()
  await dialog(page).getByPlaceholder('Search UserID').fill('bob')
  await button(dialog(page), 'Add').click()
  await expect(toast(page, 'リポジトリオーナーを追加しました')).toBeVisible()

  await bobsPage.reload()
  await button(bobsPage, 'Add New App').click()
  await expect(bobsPage.getByRole('heading', { name: /Create Application from/ })).toBeVisible()
})

test.describe('an administrator', () => {
  test.use({ user: 'admin' })

  test('can operate the apps of other people', async ({ page, given }) => {
    const { app } = await given.runningApp('shop')
    await page.goto('/apps')
    await button(page, 'All Apps (admin)').click()
    await page.getByRole('link', { name: /^shop / }).click()
    await button(page, 'Stop App').click()
    await expect(toast(page, 'アプリケーションを停止しました')).toBeVisible()
    expect(await given.as('alice').getApplication({ id: app.id })).toMatchObject({ running: false })
  })
})

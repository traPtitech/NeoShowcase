import { expect, test } from '../support/test'
import { button, dialog, field, toast } from '../support/ui'

const publicKey = 'ssh-ed25519 AAAAC3NzaC1lZDI1NTE5AAAAIHGRPvfNMEE1Fis2+YylYHTKN5GkOQqAQR9S8f/wHtgu alice@laptop'

test('an SSH key is registered for access to containers, and removed again', async ({
  page,
  given,
  context,
  expectConsoleErrors,
}) => {
  const { app } = await given.runningApp('shop')
  const { ssh, version, revision } = await given.as('alice').getSystemInfo({})
  await context.grantPermissions(['clipboard-read', 'clipboard-write'])
  expectConsoleErrors(/status of 400/)

  await test.step('find the settings in the user menu', async () => {
    await page.goto('/')
    await page.getByRole('button', { name: /alice/ }).click()
    await expect(page.getByRole('menuitem', { name: 'Wiki' })).toBeVisible()
    await expect(page.getByRole('menuitem', { name: `${version} (${revision})` })).toBeVisible()
    await page.getByRole('menuitem', { name: 'Settings' }).getByRole('link').click()
    await expect(page).toHaveURL('/settings')
    await expect(page.getByText('No Keys Registered')).toBeVisible()
  })

  await test.step('what is not a public key is refused', async () => {
    await button(page, 'Add New SSH Key').click()
    await field(dialog(page), 'Name').fill('laptop')
    await field(dialog(page), 'Key').fill('-----BEGIN OPENSSH PRIVATE KEY-----')
    await button(dialog(page), 'Add').click()
    await expect(toast(page, '公開鍵の追加に失敗しました')).toContainText('invalid public key')
    await expect(field(dialog(page), 'Name'), 'the dialog stays open, to correct it').toHaveValue('laptop')
  })

  await test.step('add the key', async () => {
    await field(dialog(page), 'Key').fill(publicKey)
    await button(dialog(page), 'Add').click()
    await expect(toast(page, '公開鍵を追加しました')).toBeVisible()
    await expect(dialog(page)).toBeHidden()
    await expect(page.getByText('laptop', { exact: true })).toBeVisible()
  })

  await test.step('copy the command to log in to a container', async () => {
    await page.goto(`/apps/${app.id}`)
    const command = `ssh -p ${ssh?.port} ${app.id}@${ssh?.host}`
    await page.getByText(command).locator('..').getByRole('button').click()
    expect(await page.evaluate(() => navigator.clipboard.readText())).toBe(command)
  })

  await test.step('remove the key', async () => {
    await page.goto('/settings')
    await button(page, 'Delete').click()
    await expect(dialog(page)).toContainText('laptop')
    await button(dialog(page), 'Yes, Delete').click()
    await expect(toast(page, '公開鍵を削除しました')).toBeVisible()
    await expect(page.getByText('No Keys Registered')).toBeVisible()
    expect((await given.as('alice').getUserKeys({})).keys).toEqual([])
  })
})

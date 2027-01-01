import { expect, test } from '../support/test'
import { button, dialog, openTab, toast } from '../support/ui'

test('an app nobody needs any more is removed, with its repository', async ({ page, given, expectConsoleErrors }) => {
  const { app, repo } = await given.runningApp('shop')
  expectConsoleErrors(/status of 400/)

  const deleteApp = async () => {
    await button(page, 'Delete Application').click()
    await expect(dialog(page)).toContainText('shop')
    await button(dialog(page), 'Yes, Delete').click()
  }

  await test.step('the repository cannot go before the app', async () => {
    await page.goto(`/repos/${repo.id}/settings`)
    await expect(button(page, 'Delete Repository')).toBeDisabled()
  })

  await test.step('a running app cannot be deleted', async () => {
    await page.goto(`/apps/${app.id}/settings`)
    await deleteApp()
    await expect(toast(page, 'アプリケーションの削除に失敗しました')).toContainText(
      'stop the application first before deleting',
    )
    await button(dialog(page), 'No, Cancel').click()
    await expect(dialog(page)).toBeHidden()
    await expect(given.as('alice').getApplication({ id: app.id })).resolves.toMatchObject({ running: true })
  })

  await test.step('stop it, then delete it', async () => {
    await openTab(page, 'Info')
    await button(page, 'Stop App').click()
    await expect(toast(page, 'アプリケーションを停止しました')).toBeVisible()
    await openTab(page, 'Settings')
    await deleteApp()
    await expect(toast(page, 'アプリケーションを削除しました')).toBeVisible()
    await expect(page).toHaveURL('/apps')
    await expect(page.getByText('No Apps Found')).toBeVisible()
    await expect(given.as('alice').getApplication({ id: app.id })).rejects.toThrow('not found')
  })

  await test.step('delete the repository', async () => {
    await page.goto(`/repos/${repo.id}/settings`)
    await button(page, 'Delete Repository').click()
    await button(dialog(page), 'Yes, Delete').click()
    await expect(toast(page, 'リポジトリを削除しました')).toBeVisible()
    await expect(page).toHaveURL('/apps')
    await expect(given.as('alice').getRepository({ repositoryId: repo.id })).rejects.toThrow('not found')
  })
})

test('a deletion is not carried out unless it is confirmed', async ({ page, given, front }) => {
  const app = await given.app('shop')
  await page.goto(`/apps/${app.id}/settings`)

  await button(page, 'Delete Application').click()
  await button(dialog(page), 'No, Cancel').click()
  await expect(dialog(page)).toBeHidden()

  await button(page, 'Delete Application').click()
  await page.keyboard.press('Escape')
  await expect(dialog(page)).toBeHidden()

  expect(front.requestsTo('deleteApplication')).toEqual([])
})

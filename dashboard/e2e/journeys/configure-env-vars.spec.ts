import type { Scenario } from '../support/scenario'
import { expect, test } from '../support/test'
import { button, EnvVarEditor, skippableTime, soon, toast } from '../support/ui'

/** The variables that are not set by the system. */
const userVars = async (given: Scenario, appId: string) => {
  const { variables } = await given.as('alice').getEnvVars({ id: appId })
  return Object.fromEntries(variables.filter((v) => !v.system).map((v) => [v.key, v.value]))
}

test('environment variables are added, changed and deleted, and survive a reload', async ({ page, given, front }) => {
  const app = await given.app('shop', {
    config: {
      buildConfig: { case: 'runtimeBuildpack', value: { runtimeConfig: { useMariadb: true } } },
      autoShutdown: {},
    },
  })
  const applicationId = app.id
  await given.as('alice').setEnvVar({ applicationId, key: 'LOG_LEVEL', value: 'debug' })
  await given.as('alice').setEnvVar({ applicationId, key: 'OLD_KEY', value: 'x' })
  const editor = new EnvVarEditor(page)

  await page.goto(`/apps/${app.id}/settings/envVars`)
  const system = await editor.rowOf('NS_MARIADB_HOSTNAME')
  await expect(system.key).toBeDisabled()
  await expect(system.value).toBeDisabled()
  await expect(button(page, 'Save')).toBeDisabled()

  await (await editor.rowOf('LOG_LEVEL')).value.fill('info')
  const old = await editor.rowOf('OLD_KEY')
  // a row is deleted by emptying it
  await old.value.fill('')
  await old.key.fill('')
  await editor.add('API_TOKEN', 'p@ss word=日本語')
  await button(page, 'Save').click()
  await expect(toast(page, '環境変数を更新しました')).toBeVisible()
  await expect(button(page, 'Save')).toBeDisabled()

  expect(await userVars(given, app.id)).toEqual({ LOG_LEVEL: 'info', API_TOKEN: 'p@ss word=日本語' })
  expect(front.requestsTo('setEnvVar'), 'unchanged variables are not sent').toHaveLength(2)

  await page.reload()
  await expect((await editor.rowOf('API_TOKEN')).value).toHaveValue('p@ss word=日本語')
  expect(await editor.currentKeys()).not.toContain('OLD_KEY')
})

test('mistakes are pointed out, and changes can be discarded', async ({ page, given, expectConsoleErrors }) => {
  const app = await given.app('shop')
  await given.as('alice').setEnvVar({ applicationId: app.id, key: 'LOG_LEVEL', value: 'debug' })
  expectConsoleErrors(/status of 400/)
  const editor = new EnvVarEditor(page)
  await page.goto(`/apps/${app.id}/settings/envVars`)

  await editor.add('LOG_LEVEL', 'info')
  await button(page, 'Save').click()
  await expect(page.getByText('同じキーの環境変数が存在します').first()).toBeVisible()

  await button(page, 'Discard Changes').click()
  await expect(page.getByText('同じキーの環境変数が存在します')).toHaveCount(0)
  await expect.poll(editor.currentKeys).toEqual(['LOG_LEVEL', ''])

  await editor.add('MY-KEY', 'x')
  await button(page, 'Save').click()
  await expect(toast(page, '環境変数の更新に失敗しました')).toContainText('invalid environment variable')
  expect(await editor.currentKeys(), 'the draft is kept').toContain('MY-KEY')
  expect(await userVars(given, app.id)).toEqual({ LOG_LEVEL: 'debug' })
})

test('a changed variable takes effect with the next start', async ({ page, given, outside }) => {
  const { app } = await given.runningApp('shop')
  const { eventually } = await skippableTime(page)
  await page.goto(`/apps/${app.id}/settings/envVars`)
  await new EnvVarEditor(page).add('LOG_LEVEL', 'debug')
  await button(page, 'Save').click()
  await expect(toast(page, '環境変数を更新しました')).toBeVisible()

  await page.getByRole('link', { name: 'Info', exact: true }).click()
  await button(page, 'Restart App').click()
  await expect(toast(page, 'アプリケーションを再起動しました')).toBeVisible()
  // the environment is part of the build
  const build = await outside.nextBuild(app.id)
  await build.finish('succeeded')
  await eventually(() => soon(page.getByRole('link', { name: /feat: initial release/ })).toHaveCount(2))
})

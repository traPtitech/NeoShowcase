import { commitHash } from '../support/scenario'
import { expect, test } from '../support/test'
import { button, choose, field, openTab, skippableTime, soon, toast } from '../support/ui'

test('a push that breaks the build is investigated and fixed by another push', async ({ page, given, outside }) => {
  const { app, repo } = await given.runningApp('shop')
  await given.push(repo, 'feat: break everything')
  await given.as('alice').refreshRepository({ repositoryId: repo.id })
  const broken = await outside.nextBuild(app.id)
  await broken.writeLog('compiling\nerror: \u001b[31mundefined variable\u001b[0m\n')
  await broken.finish('failed')
  await given.untilFinished(broken)
  const { eventually } = await skippableTime(page)

  await test.step('the failure stands out, while the last good version keeps running', async () => {
    await page.goto(`/apps/${app.id}`)
    await expect(page.getByText('Running', { exact: true })).toBeVisible()
    await expect(page.getByText('Latest', { exact: true }), 'the deployed build is not the latest').toBeHidden()
  })

  await test.step('read the log of the failed build', async () => {
    await page.getByRole('link', { name: /feat: break everything/ }).click()
    await expect(page.getByText('Failed', { exact: true })).toBeVisible()
    await expect(page.getByText('undefined variable')).toHaveCSS('color', 'rgb(170, 0, 0)')
    await expect(page.getByText('\u001b'), 'escape sequences are interpreted').toBeHidden()
  })

  await test.step('push a fix and fetch it right away', async () => {
    await given.push(repo, 'fix: repair everything', commitHash('f1c'))
    await openTab(page, 'Info')
    await button(page, 'Refresh Commit').click()
    await expect(button(page, 'Refresh Commit')).toBeDisabled()
    await eventually(() => soon(page.getByRole('link', { name: /fix: repair everything/ })).toBeVisible())
    await expect(page.getByText('main → f1cf1cf')).toBeVisible()
  })

  await test.step('the fix gets deployed', async () => {
    const fixed = await outside.nextBuild(app.id)
    await fixed.finish('succeeded')
    await eventually(() => soon(page.getByRole('link', { name: /fix: repair everything Current/ })).toBeVisible())
    await expect(page.getByText('Latest', { exact: true })).toBeVisible()
  })
})

test('a wrong build setting is fixed, which starts a new build', async ({ page, given, outside }) => {
  const { app } = await given.failedApp('shop')
  const { eventually } = await skippableTime(page)

  await page.goto(`/apps/${app.id}/settings/build`)
  await choose(page, 'Build Type', 'Dockerfile')
  await button(page, 'Save').click()
  await expect(page.getByText('Enter Dockerfile Name')).toBeVisible()
  await field(page, 'Dockerfile Name').fill('Dockerfile')
  await button(page, 'Save').click()
  await expect(toast(page, 'アプリケーション設定を更新しました')).toBeVisible()
  expect((await given.as('alice').getApplication({ id: app.id })).config?.buildConfig).toMatchObject({
    case: 'runtimeDockerfile',
    value: { dockerfileName: 'Dockerfile' },
  })

  const retried = await outside.nextBuild(app.id)
  await retried.finish('succeeded')
  await openTab(page, 'Info')
  await eventually(() => soon(page.getByText('Running', { exact: true })).toBeVisible())
})

test('a build that failed for an external reason is run again as it is', async ({ page, given, outside }) => {
  const { app, build } = await given.failedApp('shop')
  const { eventually } = await skippableTime(page)

  await page.goto(`/apps/${app.id}/builds/${build.id}`)
  await button(page, 'Rebuild').click()
  await expect(toast(page, '再ビルドを開始しました')).toBeVisible()
  await expect(page).toHaveURL(`/apps/${app.id}`)
  await openTab(page, 'Build History')
  await eventually(() => soon(page.getByRole('link', { name: /feat: initial release/ })).toHaveCount(2))
  const again = await outside.nextBuild(app.id)
  expect(again.commit).toBe(build.commit)
})

test('a build started by mistake is cancelled', async ({ page, given }) => {
  const { app, build } = await given.buildingApp('shop')
  await build.writeLog('step 1\n')
  const { eventually } = await skippableTime(page)

  await page.goto(`/apps/${app.id}/builds/${build.id}`)
  await expect(page.getByText('step 1')).toBeVisible()
  await button(page, 'Cancel Build').click()
  await expect(toast(page, 'ビルドをキャンセルしました')).toBeVisible()
  await eventually(() => soon(page.getByText('Cancelled', { exact: true })).toBeVisible())
  await expect(button(page, 'Cancel Build')).toBeHidden()
})

test('a build that waits for its turn is cancelled', async ({ page, given }) => {
  const { build: first } = await given.buildingApp('first') // keeps the only builder busy
  const app = await given.app('second', { startOnCreate: true })
  const { eventually } = await skippableTime(page)

  await page.goto(`/apps/${app.id}`)
  await eventually(() => page.getByRole('link', { name: /feat: initial release/ }).click({ timeout: 500 }))
  await expect(page.getByText('Queued', { exact: true })).toBeVisible()
  await button(page, 'Cancel Build').click()
  await eventually(() => soon(page.getByText('Cancelled', { exact: true })).toBeVisible())

  // so that it is not its turn after the first one either
  await first.finish('succeeded')
  await given.untilFinished(first)
  await eventually(() => soon(page.getByText('Cancelled', { exact: true })).toBeVisible())
})

test('a build whose live log got lost says so, and shows the archived log in the end', async ({
  page,
  given,
  expectConsoleErrors,
}) => {
  const { app, build } = await given.buildingApp('shop')
  await build.writeLog('step 1\n')
  await build.loseLog()
  expectConsoleErrors(/status of 412/)
  const { eventually } = await skippableTime(page)

  await page.goto(`/apps/${app.id}/builds/${build.id}`)
  await expect(page.getByText('実行中のログは失われました')).toBeVisible()
  await build.writeLog('step 2\n')
  await build.finish('succeeded')
  await eventually(() => soon(page.getByText('step 2')).toBeVisible())
})

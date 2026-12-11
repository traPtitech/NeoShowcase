import { readFile } from 'node:fs/promises'
import { AutoShutdownConfig_StartupBehavior } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { minutesAgo } from '../support/scenario'
import { expect, test } from '../support/test'
import { button, checkboxLabel, dialog, openTab, skippableTime, soon, toast } from '../support/ui'

test('an app is stopped, started and restarted', async ({ page, given }) => {
  const { app } = await given.runningApp('shop')
  const { eventually } = await skippableTime(page)
  await page.goto(`/apps/${app.id}`)

  await button(page, 'Stop App').click()
  await expect(toast(page, 'アプリケーションを停止しました')).toBeVisible()
  await expect(page.getByText('Idle', { exact: true })).toBeVisible()
  await expect(button(page, 'Stop App')).toBeDisabled()
  await expect(page.getByText('SSHアクセスはできません')).toBeVisible()
  expect(await given.as('alice').getApplication({ id: app.id })).toMatchObject({ running: false })

  await button(page, 'Start App').click()
  await expect(toast(page, 'アプリケーションを起動しました')).toBeVisible()
  await eventually(() => soon(page.getByText('Running', { exact: true })).toBeVisible())

  await button(page, 'Restart App').click()
  await expect(toast(page, 'アプリケーションを再起動しました')).toBeVisible()
})

test('a crash shows up on the open page, and is investigated in the container log', async ({
  page,
  given,
  outside,
  front,
  expectConsoleErrors,
}) => {
  const { app } = await given.runningApp('shop')
  await outside.writeAppLog(app.id, 'listening on :8080', minutesAgo(10))
  const { eventually } = await skippableTime(page)

  await page.goto(`/apps/${app.id}`)
  await expect(page.getByText('listening on :8080')).toBeVisible()

  await test.step('new lines appear as they are written, with their colors and without being run as HTML', async () => {
    await outside.writeAppLog(app.id, '\u001b[32mGET / 200\u001b[0m')
    await outside.writeAppLog(app.id, '<img src=x onerror="throw new Error(1)">')
    await expect(page.getByText('GET / 200', { exact: true })).toHaveCSS('color', 'rgb(0, 170, 0)')
    await expect(page.getByText('<img src=x')).toBeVisible()
  })

  await test.step('the log goes on after the connection was lost, without repeating lines', async () => {
    expectConsoleErrors(/ERR_INCOMPLETE_CHUNKED_ENCODING|network error/)
    front.breakConnections('getOutputStream')
    await outside.writeAppLog(app.id, 'panic: out of memory')
    await eventually(() => soon(page.getByText('panic: out of memory')).toBeVisible())
    await expect(page.getByText('GET / 200', { exact: true })).toHaveCount(1)
  })

  await test.step('the state follows', async () => {
    await outside.setContainer(app.id, 'errored', 'OOMKilled (exit code 137)')
    await eventually(() => soon(page.getByText('Error', { exact: true })).toBeVisible())
    await expect(page.getByText('OOMKilled (exit code 137)')).toBeVisible()
  })
})

test('older log lines are loaded on demand', async ({ page, given, outside }) => {
  const { app } = await given.runningApp('shop')
  for (let i = 150; i > 0; i--) await outside.writeAppLog(app.id, `line ${i}.`, minutesAgo(i))

  await page.goto(`/apps/${app.id}`)
  await expect(page.getByText(/line 1\.$/)).toBeVisible()
  await expect(page.getByText(/line 100\.$/)).toBeVisible()
  await expect(page.getByText(/line 101\.$/)).toBeHidden()

  await button(page, 'Load more').click()
  await expect(page.getByText(/line 150\.$/)).toBeVisible()
  await expect(page.getByText(/line \d+\.$/)).toHaveCount(150)
  await expect(page.getByText(/line \d+\.$/).first()).toHaveText(/line 150\.$/)
})

test('the log is exported to a file', async ({ page, given, outside }) => {
  const { app } = await given.runningApp('shop')
  await outside.writeAppLog(app.id, 'starting', minutesAgo(5))
  await outside.writeAppLog(app.id, 'started', minutesAgo(4))

  await page.goto(`/apps/${app.id}`)
  await expect(page.getByText('started')).toBeVisible()
  await button(page, 'Export Logs').click()

  const exportAs = async (name: string, nth: number) => {
    const downloading = page.waitForEvent('download')
    await button(dialog(page), name).nth(nth).click()
    const download = await downloading
    return { filename: download.suggestedFilename(), content: await readFile(await download.path(), 'utf8') }
  }

  await test.step('the lines on screen, as text', async () => {
    const { filename, content } = await exportAs('Export as .txt', 0)
    expect(filename).toBe('neoshowcase-logs-shop.txt')
    expect(content).toMatch(/^\d{4}-\S+Z starting\n\d{4}-\S+Z started$/)
  })

  await test.step('a period, as JSON', async () => {
    await dialog(page).getByPlaceholder('7', { exact: true }).fill('1')
    const { filename, content } = await exportAs('Export as .json', 1)
    expect(filename).toBe('neoshowcase-logs-shop.json')
    expect(JSON.parse(content)).toEqual([
      { time: expect.stringMatching(/^\d{4}-.*Z$/), log: 'starting' },
      { time: expect.stringMatching(/^\d{4}-.*Z$/), log: 'started' },
    ])
  })
})

test('the resource usage is shown per metric', async ({ page, given, front }) => {
  const { app } = await given.runningApp('shop')
  await page.goto(`/apps/${app.id}`)
  const requested = () => front.requestsTo('getApplicationMetrics').map((r) => r.metricsName)

  await expect(page.locator('canvas')).toBeVisible()
  expect(requested()).toEqual(['CPU'])
  await button(page, 'Memory').click()
  await expect(button(page, 'Memory')).toHaveAttribute('data-active', 'true')
  await expect.poll(requested).toEqual(['CPU', 'Memory'])
  await expect(page.locator('canvas')).toBeVisible()
})

test('an app that is rarely used is put to sleep while idle', async ({ page, given, outside }) => {
  const { app } = await given.runningApp('shop')
  const { eventually } = await skippableTime(page)

  await page.goto(`/apps/${app.id}/settings/build`)
  await checkboxLabel(page, '自動シャットダウン').click()
  await page.locator('label').filter({ hasText: 'Loading Page' }).click()
  await button(page, 'Save').click()
  await expect(toast(page, 'アプリケーション設定を更新しました')).toBeVisible()
  expect((await given.as('alice').getApplication({ id: app.id })).config?.autoShutdown).toMatchObject({
    enabled: true,
    startup: AutoShutdownConfig_StartupBehavior.LOADING_PAGE,
  })
  await openTab(page, 'Info')
  await eventually(async () => {
    await outside.setContainer(app.id, 'missing') // until after the deployment that saving has started
    await soon(page.getByText('Sleeping', { exact: true })).toBeVisible()
  })
  expect((await given.as('alice').getBuilds({ id: app.id })).builds, 'does not need a new build').toHaveLength(1)
  await expect(page.getByText('アプリのURLにアクセスがあった場合、自動的に起動します')).toBeVisible()
})

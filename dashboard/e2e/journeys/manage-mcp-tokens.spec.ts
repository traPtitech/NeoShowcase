import { expect, test } from '../support/test'
import { button, dialog, field } from '../support/ui'

test('MCP access is restricted to selected applications and can be revoked', async ({
  page,
  given,
  neoShowcase,
  request,
}) => {
  const { app, build } = await given.runningApp('shop', { log: 'private log' })
  const other = await given.runningApp('other')
  await page.goto('/settings')
  await button(page, 'New MCP Token').click()
  await field(dialog(page), 'Name').fill('assistant')
  await expect(button(dialog(page), 'Create Token')).toBeDisabled()
  const target = `shop · ${app.refName} · ${app.id}`
  await dialog(page).getByRole('checkbox', { name: target, exact: true }).check()
  await dialog(page).getByRole('checkbox', { name: 'ビルド履歴の閲覧も許可する' }).check()
  const control = dialog(page).getByRole('checkbox', { name: '選択したアプリの起動・再起動・停止を許可する' })
  await expect(control).not.toBeChecked()
  await control.check()
  await expect(dialog(page).getByText(/同じリポジトリ/)).toBeVisible()
  await button(dialog(page), 'Create Token').click()
  const token = await field(dialog(page), 'Bearer Token').inputValue()
  expect(token).toMatch(/^nsmcp_/)
  await button(dialog(page), 'Done').click()
  await expect(page.getByText(target, { exact: true })).toBeVisible()
  await expect(page.getByText('assistant', { exact: true })).toBeVisible()
  await expect(page.getByText('ビルド履歴・起動・再起動・停止')).toBeVisible()
  await button(page, 'New MCP Token').click()
  await expect(control).not.toBeChecked()
  await expect(field(dialog(page), 'Name')).toHaveValue('')
  await expect(field(dialog(page), 'Bearer Token')).toHaveCount(0)
  await button(dialog(page), 'Cancel').click()

  const call = (name: string, args: Record<string, string>, bearer = token) =>
    request.post(`${neoShowcase.api}/mcp`, {
      headers: {
        Authorization: `Bearer ${bearer}`,
        Accept: 'application/json, text/event-stream',
        'MCP-Protocol-Version': '2025-11-25',
      },
      data: { jsonrpc: '2.0', id: 1, method: 'tools/call', params: { name, arguments: args } },
    })
  const list = () => call('list_applications', {})
  const [issued] = (await given.as('alice').getMCPTokens({})).tokens
  expect(issued.applicationIds).toEqual([app.id])
  expect(issued.controlApplications).toBe(true)
  expect((await given.as('bob').getMCPTokens({})).tokens).toEqual([])
  await given.as('bob').revokeMCPToken({ id: issued.id })
  const response = await list()
  expect(response.status()).toBe(200)
  const body = await response.text()
  expect(body).toContain(app.id)
  expect(body).not.toContain('other')
  const details = await (await call('get_build', { application_id: app.id, build_id: build.id })).text()
  expect(details).toContain(build.id)
  expect(details).not.toContain('private log')
  const denied = await call('get_build', { application_id: app.id, build_id: other.build.id })
  expect((await denied.json()).result.isError).toBe(true)
  const stopOther = await call('stop_application', { application_id: other.app.id })
  expect((await stopOther.json()).result.isError).toBe(true)
  const alice = given.as('alice')
  const readOnly = await alice.createMCPToken({ name: 'reader', applicationIds: [app.id], lifetimeDays: 1 })
  const deniedStop = await call('stop_application', { application_id: app.id }, readOnly.token)
  expect((await deniedStop.json()).error).toBeDefined()
  expect(await alice.getApplication({ id: app.id })).toMatchObject({ running: true })
  const reader = (await alice.getMCPTokens({})).tokens.find((t) => t.name === 'reader')
  if (!reader) throw new Error('Missing read-only token')
  await alice.revokeMCPToken({ id: reader.id })
  expect(await alice.getApplication({ id: other.app.id })).toMatchObject({ running: true })
  await call('stop_application', { application_id: app.id })
  expect(await alice.getApplication({ id: app.id })).toMatchObject({ running: false })
  await call('start_application', { application_id: app.id })
  expect(await alice.getApplication({ id: app.id })).toMatchObject({ running: true })
  const bob = await given.as('bob').getMe({})
  await given.as('alice').updateApplication({ id: app.id, ownerIds: { ownerIds: [bob.id] } })
  expect(await (await list()).text()).not.toContain(app.id)
  const formerOwner = await call('list_builds', { application_id: app.id })
  expect((await formerOwner.json()).result.isError).toBe(true)
  const stopAfterTransfer = await call('stop_application', { application_id: app.id })
  expect((await stopAfterTransfer.json()).result.isError).toBe(true)
  await page.reload()
  await expect(page.getByText(`利用不可 · ${app.id}`, { exact: true })).toBeVisible()
  await button(page, 'Revoke').click()
  await button(dialog(page), 'Yes, Revoke').click()
  await expect(page.getByText('No MCP Tokens')).toBeVisible()
  expect((await list()).status()).toBe(401)
})

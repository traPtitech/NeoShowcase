import { AuthenticationType, PortPublicationProtocol } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { expect, test } from '../support/test'
import { button, choose, openTab, radio, toast, UrlEditor } from '../support/ui'

test('a URL is added, restricted to members, moved and removed', async ({ page, given }) => {
  const { app } = await given.runningApp('shop')
  const websites = async () => (await given.as('alice').getApplication({ id: app.id })).websites
  const fqdns = async () => (await websites()).map((w) => w.fqdn)
  const urls = new UrlEditor(page)
  const save = async () => {
    await button(page, 'Save').click()
    await expect(toast(page, 'ウェブサイト設定を更新しました').first()).toBeVisible()
    await expect(button(page, 'Save')).toBeDisabled()
  }

  const openSettings = () => page.goto(`/apps/${app.id}/settings/urls`)
  await openSettings()

  await test.step('add one, for members only', async () => {
    await button(page, 'Add URL').click()
    await button(page, 'Save').click()
    await expect(page.getByText('Please Enter Subdomain Name')).toBeVisible()
    await urls.subdomains.fill('shop')
    await urls.httpPorts.fill('8080')
    await page.getByText('詳細').click()
    await choose(page, '部員認証', 'HARD')
    await save()
    await expect.poll(websites).toMatchObject([
      {
        fqdn: 'shop.ns.example.com',
        pathPrefix: '/',
        httpPort: 8080,
        https: true,
        authentication: AuthenticationType.HARD,
      },
    ])
  })

  await test.step('add a second one', async () => {
    await button(page, 'Add More').click()
    await urls.subdomains.nth(1).fill('shop-api')
    await urls.pathPrefixes.nth(1).fill('v1')
    await save()
    await openTab(page, 'Info')
    await expect(page.getByRole('link', { name: 'https://shop.ns.example.com/' })).toBeVisible()
    await expect(page.getByRole('link', { name: 'https://shop-api.ns.example.com/v1' })).toBeVisible()
  })

  await test.step('change the first, which keeps its other settings', async () => {
    await openSettings()
    await urls.subdomains.nth(await urls.rowOf('shop')).fill('store')
    await save()
    await expect.poll(fqdns).toEqual(['shop-api.ns.example.com', 'store.ns.example.com'])
    expect((await websites()).find((w) => w.fqdn === 'store.ns.example.com')).toMatchObject({
      httpPort: 8080,
      authentication: AuthenticationType.HARD,
    })
  })

  await test.step('remove it', async () => {
    await openSettings()
    await button(page, 'Delete')
      .nth(await urls.rowOf('store'))
      .click()
    await expect(urls.subdomains).toHaveCount(1)
    await expect(urls.subdomains).toHaveValue('shop-api')
    await save()
    await expect.poll(fqdns).toEqual(['shop-api.ns.example.com'])
  })
})

test('a URL that somebody else uses is refused, and can be corrected', async ({ page, given, expectConsoleErrors }) => {
  const app = await given.app('shop')
  await given.app('other', {
    owner: 'bob',
    websites: [{ fqdn: 'taken.ns.example.com', pathPrefix: '/', https: true, httpPort: 80 }],
  })
  expectConsoleErrors(/status of 400/)
  const urls = new UrlEditor(page)

  await page.goto(`/apps/${app.id}/settings/urls`)
  await button(page, 'Add URL').click()
  await urls.subdomains.fill('taken')
  await button(page, 'Save').click()
  await expect(toast(page, 'ウェブサイト設定の更新に失敗しました')).toContainText('website conflict')
  await expect(urls.subdomains, 'the draft is kept').toHaveValue('taken')
  expect((await given.as('alice').getApplication({ id: app.id })).websites).toEqual([])

  await urls.subdomains.fill('free')
  await button(page, 'Save').click()
  await expect(toast(page, 'ウェブサイト設定を更新しました')).toBeVisible()
})

test('members-only access is not offered on a domain that does not support it', async ({ page, given }) => {
  const app = await given.app('shop', {
    websites: [{ fqdn: 'example.org', pathPrefix: '/', https: true, httpPort: 80 }],
  })

  await page.goto(`/apps/${app.id}/settings/urls`)
  await page.getByText('詳細').click()
  await expect(radio(page, '部員認証', 'OFF')).toBeChecked()
  await expect(radio(page, '部員認証', 'HARD')).toBeDisabled()
})

test('a port is published, and unpublished', async ({ page, given, front }) => {
  const { app } = await given.runningApp('game')
  const ports = async () => (await given.as('alice').getApplication({ id: app.id })).portPublications
  const internetPort = page.getByPlaceholder('39000')
  const applicationPort = page.getByPlaceholder('8080')

  await page.goto(`/apps/${app.id}/settings/portForwarding`)
  await expect(page.getByText('ポート公開が設定されていません')).toBeVisible()
  await button(page, 'Add Port Forwarding').click()
  await expect
    .poll(async () => Number(await internetPort.inputValue()), 'an available port is suggested')
    .toBeGreaterThanOrEqual(39000)

  await internetPort.fill('80')
  await applicationPort.fill('25565')
  await button(page, 'Save').click()
  await expect(page.getByText('Please enter the available port')).toBeVisible()
  expect(front.requestsTo('updateApplication')).toEqual([])

  await internetPort.fill('39025')
  await button(page, 'Save').click()
  await expect(toast(page, 'ポート公開設定を更新しました')).toBeVisible()
  await expect
    .poll(ports)
    .toMatchObject([{ internetPort: 39025, applicationPort: 25565, protocol: PortPublicationProtocol.TCP }])

  await page.reload()
  await expect(internetPort).toHaveValue('39025')
  await button(page, 'Delete').click()
  await button(page, 'Save').click()
  await expect(page.getByText('ポート公開が設定されていません')).toBeVisible()
  await expect.poll(ports).toEqual([])
})

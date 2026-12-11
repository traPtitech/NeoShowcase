import { readFile } from 'node:fs/promises'
import { GetApplicationsRequest_Scope } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { expect, test } from '../support/test'
import {
  button,
  checkboxLabel,
  choose,
  field,
  openTab,
  select,
  selectBranch,
  skippableTime,
  soon,
  toast,
} from '../support/ui'

test('a frontend developer publishes a static site built by a command, and downloads what was built', async ({
  page,
  given,
  outside,
}) => {
  const repo = await given.repository('homepage')
  const { eventually } = await skippableTime(page)

  await test.step('start from the repository', async () => {
    await page.goto(`/repos/${repo.id}`)
    await expect(page.getByText('No Apps')).toBeVisible()
    await button(page, 'Add New App').click()
    await expect(page.getByRole('heading', { name: 'Create Application from homepage' })).toBeVisible()
  })

  await test.step('what is missing is pointed out before moving on', async () => {
    await button(page, 'Next').click()
    await expect(page.getByText('Enter Application Name')).toBeVisible()
    await expect(page.getByText('Enter Branch Name')).toBeVisible()

    await field(page, 'Application Name').fill('homepage')
    await selectBranch(page, 'main')
    await choose(page, 'Deploy Type', 'Static')
    await choose(page, 'Build Type', 'Command')
    await field(page, 'Base Image').fill('node:26')
    await field(page, 'Build Command').fill('npm ci && npm run build')
    await button(page, 'Next').click()
    await expect(page.getByText('Enter Artifact Path')).toBeVisible()
  })

  await test.step('complete the build settings', async () => {
    await field(page, 'Artifact Path').fill('dist')
    await choose(page, 'Is SPA (Single Page Application)', 'Yes')
    await checkboxLabel(page, '今すぐ起動する').click()
    await button(page, 'Next').click()
  })

  await test.step('publish it on a custom domain', async () => {
    await button(page, 'Add URL').click()
    await select(page, '.ns.example.com', 'example.org')
    await expect(page.getByPlaceholder('subdomain'), 'a fixed domain takes no subdomain').toBeHidden()
    await button(page, 'Create Application').click()
    await expect(toast(page, 'アプリケーションを登録しました')).toBeVisible()
  })

  const [app] = (await given.as('alice').getApplications({ scope: GetApplicationsRequest_Scope.MINE })).applications
  expect(app.config?.buildConfig).toMatchObject({
    case: 'staticCmd',
    value: {
      baseImage: 'node:26',
      buildCmd: 'npm ci && npm run build',
      staticConfig: { artifactPath: 'dist', spa: true },
    },
  })

  await test.step('start it later', async () => {
    await expect(page.getByText('No Builds')).toBeVisible()
    await button(page, 'Start App to Trigger Builds').click()
    await expect(toast(page, 'アプリケーションを起動しました')).toBeVisible()
    await eventually(() => soon(page.getByRole('link', { name: /feat: initial release/ })).toBeVisible())
  })

  const build = await outside.nextBuild()
  await build.finish('succeeded', Buffer.from('site content'))

  await test.step('it is being served', async () => {
    await eventually(() => soon(page.getByText('Serving', { exact: true })).toBeVisible())
    await expect(page.getByRole('link', { name: 'https://example.org/' })).toBeVisible()
    await expect(page.getByText('SSH Access'), 'there is no container to log in to').toBeHidden()
  })

  await test.step('download the artifact', async () => {
    await openTab(page, 'Build History')
    await page.getByRole('link', { name: /feat: initial release/ }).click()
    await expect(page.getByText('website.tar.gz')).toBeVisible()
    const downloading = page.waitForEvent('download')
    await button(page, 'Download').click()
    const download = await downloading
    expect(download.suggestedFilename()).toBe('website.tar.gz')
    expect(await readFile(await download.path(), 'utf8')).toBe('site content')
  })
})

test('a domain that another app occupies is not offered', async ({ page, given }) => {
  const repo = await given.repository('homepage')
  await given.app('other', { repo, websites: [{ fqdn: 'example.org', pathPrefix: '/', https: true, httpPort: 80 }] })

  await page.goto(`/apps/new?repositoryID=${repo.id}`)
  await field(page, 'Application Name').fill('homepage')
  await selectBranch(page, 'main')
  await choose(page, 'Deploy Type', 'Runtime')
  await choose(page, 'Build Type', 'Buildpack')
  await button(page, 'Next').click()
  await button(page, 'Add URL').click()
  await page.getByRole('button').filter({ hasText: '.ns.example.com' }).click()
  await expect(page.getByRole('option')).toHaveText(['.ns.example.com'])
})

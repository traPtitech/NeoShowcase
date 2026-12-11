import { commitHash } from '../support/scenario'
import { expect, test } from '../support/test'
import {
  button,
  checkboxLabel,
  choose,
  EnvVarEditor,
  field,
  selectBranch,
  skippableTime,
  soon,
  toast,
  UrlEditor,
} from '../support/ui'

test('a newcomer takes a web service from a repository URL to a running, published app', async ({ page, outside }) => {
  const url = 'https://github.com/alice/hello.git'
  const commit = commitHash('1a')
  await outside.serveRepository(url, { refs: { main: commit, develop: commit } })
  await outside.addCommit({ hash: commit, message: 'feat: say hello' })
  const { eventually } = await skippableTime(page)

  await test.step('start from an empty app list', async () => {
    await page.goto('/')
    await expect(page).toHaveURL('/apps')
    await expect(page.getByText('No Apps Found')).toBeVisible()
    await button(page, 'Add New App').click()
    await expect(page).toHaveURL('/apps/new')
  })

  await test.step('register the repository', async () => {
    await page.getByRole('link', { name: 'Register Repository' }).click()
    await field(page, 'Repository URL').fill(url)
    await expect(field(page, 'Repository Name')).toHaveValue('hello')
    await button(page, 'Register').click()
    await expect(toast(page, 'リポジトリを登録しました')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Create Application from hello' })).toBeVisible()
  })

  await test.step('configure the build', async () => {
    await field(page, 'Application Name').fill('hello-api')
    await selectBranch(page, 'main')
    await choose(page, 'Deploy Type', 'Runtime')
    await choose(page, 'Build Type', 'Buildpack')
    await page.getByRole('radiogroup').locator('label').filter({ hasText: /^Yes/ }).click()
    await checkboxLabel(page, 'MariaDB').click()
    await new EnvVarEditor(page).add('GREETING', 'hello')
    await button(page, 'Next').click()
  })

  await test.step('give it a URL and create it', async () => {
    await button(page, 'Add URL').click()
    await new UrlEditor(page).subdomains.fill('hello')
    await button(page, 'Create Application').click()
    await expect(toast(page, 'アプリケーションを登録しました')).toBeVisible()
  })

  const build = await outside.nextBuild()
  const appUrl = `/apps/${build.applicationId}`
  expect(build.commit).toBe(commit)

  await test.step('watch the build', async () => {
    await expect(page).toHaveURL(appUrl)
    await expect(page.getByText('<no build>')).toBeVisible()
    await eventually(() => page.getByRole('link', { name: /feat: say hello/ }).click({ timeout: 500 }))
    await expect(page).toHaveURL(`${appUrl}/builds/${build.id}`)
    await expect(page.getByText('Building', { exact: true })).toBeVisible()

    await build.writeLog('installing dependencies\n')
    await expect(page.getByText('installing dependencies')).toBeVisible()
    await build.writeLog('pushing the image\n')
    await expect(page.getByText('pushing the image')).toBeVisible()

    await build.finish('succeeded')
    await eventually(() => soon(page.getByText('Succeeded', { exact: true })).toBeVisible())
    await expect(page.getByText('pushing the image'), 'the archived log is shown').toBeVisible()
  })

  await test.step('see it running', async () => {
    await page.getByRole('link', { name: 'Info', exact: true }).click()
    await eventually(() => soon(page.getByText('Running', { exact: true })).toBeVisible())
    await expect(page.getByRole('link', { name: 'https://hello.ns.example.com/' })).toHaveAttribute(
      'href',
      'https://hello.ns.example.com/',
    )
    await page.getByRole('link', { name: 'Apps', exact: true }).click()
    await expect(page.getByRole('link', { name: /hello-api/ })).toContainText('main | feat: say hello')
  })

  await test.step('find the settings as they were entered', async () => {
    await page.goto(`${appUrl}/settings/envVars`)
    const values = page.getByRole('textbox')
    await expect(values.first()).toBeVisible()
    const entered = await values.evaluateAll((inputs) => inputs.map((input) => (input as HTMLInputElement).value))
    expect(entered).toEqual(expect.arrayContaining(['GREETING', 'NS_MARIADB_HOSTNAME']))
  })
})

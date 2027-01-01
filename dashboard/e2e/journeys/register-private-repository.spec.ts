import { commitHash } from '../support/scenario'
import { expect, test } from '../support/test'
import { button, choose, field, openTab, radio, toast } from '../support/ui'

const refs = { main: commitHash('a') }

test('a private repository is registered with a deploy key of its own', async ({
  page,
  outside,
  expectConsoleErrors,
}) => {
  const url = 'git@github.com:alice/secret.git'
  await outside.serveRepository(url, { refs, access: { deployKeys: ['of somebody else'] } })
  expectConsoleErrors(/status of 400/)

  await page.goto('/repos/new')

  await test.step('an SSH URL selects SSH authentication, with the shared key of NeoShowcase', async () => {
    await field(page, 'Repository URL').fill(url)
    await expect(field(page, 'Repository Name')).toHaveValue('secret')
    await expect(radio(page, '認証方法', 'SSH公開鍵認証')).toBeChecked()
    await expect(page.getByText('(NeoShowcase全体共通)')).toBeVisible()
  })

  await test.step('without the key at the git host, it is refused and the input is kept', async () => {
    await button(page, 'Register').click()
    await expect(toast(page, 'リポジトリの登録に失敗しました')).toContainText(
      'cannot fetch repository, check auth setting',
    )
    await expect(page).toHaveURL('/repos/new')
    await expect(field(page, 'Repository URL')).toHaveValue(url)
  })

  await test.step('generate a key and register it at the git host', async () => {
    await button(page, '専用公開鍵を生成する').click()
    await expect(page.getByText('(このリポジトリ専用)')).toBeVisible()
    const publicKey = await page.locator('input[readonly]').inputValue()
    expect(publicKey).toMatch(/^ssh-ed25519 /)
    await outside.serveRepository(url, { refs, access: { deployKeys: [publicKey] } })
  })

  await test.step('now it is accepted', async () => {
    await button(page, 'Register').click()
    await expect(toast(page, 'リポジトリを登録しました')).toBeVisible()
    await expect(page.getByRole('heading', { name: 'Create Application from secret' })).toBeVisible()
  })
})

test('a repository behind BASIC authentication is registered with its password', async ({ page, outside, front }) => {
  const url = 'https://git.example.com/alice/secret.git'
  await outside.serveRepository(url, { refs, access: { username: 'alice', password: 'token' } })

  await page.goto('/repos/new')
  await field(page, 'Repository URL').fill(url.replace('https', 'http'))
  await choose(page, '認証方法', 'BASIC認証')
  await button(page, 'Register').click()
  await expect(page.getByText('Enter UserName')).toBeVisible()
  await expect(page.getByText('Enter Password')).toBeVisible()

  await field(page, 'UserName').fill('alice')
  await field(page, 'Password').fill('token')
  await expect(field(page, 'Password')).toHaveAttribute('type', 'password')
  await button(page, 'Register').click()
  await expect(page.getByText('URLはhttps://から始まる必要があります'), 'no password over plain http').toBeVisible()
  expect(front.requestsTo('createRepository')).toEqual([])

  await field(page, 'Repository URL').fill(url)
  await button(page, 'Register').click()
  await expect(toast(page, 'リポジトリを登録しました')).toBeVisible()
})

test('a repository that turned private is moved to SSH, and renamed', async ({
  page,
  given,
  outside,
  expectConsoleErrors,
}) => {
  const repo = await given.repository('blog')
  const url = 'git@github.com:traPtitech/blog.git'
  await outside.serveRepository(url, { refs, access: { deployKeys: ['of somebody else'] } })
  expectConsoleErrors(/status of 400/)

  await page.goto(`/repos/${repo.id}`)
  await openTab(page, 'Settings')
  await field(page, 'Repository Name').fill('secret-blog')
  await button(page, 'Save').click()
  await expect(toast(page, 'リポジトリ名を更新しました')).toBeVisible()
  await expect(page).toHaveTitle(/secret-blog/)

  await openTab(page, 'Authorization')
  await field(page, 'Repository URL').fill(url)
  await choose(page, '認証方法', 'SSH公開鍵認証')
  await button(page, 'Save').click()
  await expect(toast(page, 'リポジトリの設定の更新に失敗しました')).toContainText('cannot fetch repository')
  await expect(field(page, 'Repository URL'), 'the draft is kept').toHaveValue(url)

  const { publicKey } = await given.as('alice').getSystemInfo({})
  await outside.serveRepository(url, { refs, access: { deployKeys: [publicKey] } })
  await button(page, 'Save').click()
  await expect(toast(page, 'リポジトリの設定を更新しました')).toBeVisible()

  await page.reload()
  await expect(field(page, 'Repository URL')).toHaveValue(url)
  await expect(radio(page, '認証方法', 'SSH公開鍵認証')).toBeChecked()
})

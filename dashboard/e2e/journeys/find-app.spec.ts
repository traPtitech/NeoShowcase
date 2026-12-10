import { expect, test } from '../support/test'
import { button, openTab } from '../support/ui'

test('an app is found among many by scope, search, filters and order', async ({ page, given }) => {
  // The list mounts only the rows near the viewport: make them all fit.
  await page.setViewportSize({ width: 1280, height: 2000 })
  await given.runningApp('shop')
  await given.failedApp('legacy')
  await given.runningApp('blog', {
    repo: await given.repository('blog-src', { url: 'https://git.trap.jp/alice/blog.git' }),
  })
  await given.app('wiki-of-bob', { owner: 'bob' })
  await given.repository('unused-repo')

  const apps = page.locator('a[href^="/apps/"]:not([href^="/apps/new"])')
  const names = () => apps.allTextContents().then((texts) => texts.map((text) => /^[a-z-]+/.exec(text)?.[0]))
  const filterItem = (text: string) => page.getByRole('menu').locator('label').filter({ hasText: text })

  await page.goto('/apps')

  await test.step('my apps, the last edited first', async () => {
    await expect.poll(names).toEqual(['blog', 'legacy', 'shop'])
  })

  await test.step('everybody’s apps', async () => {
    await button(page, 'All Apps').click()
    await expect.poll(async () => (await names()).toSorted()).toEqual(['blog', 'legacy', 'shop', 'wiki-of-bob'])
    await button(page, 'My Apps').click()
    await expect.poll(names).toEqual(['blog', 'legacy', 'shop'])
    await expect(button(page, 'All Apps (admin)'), 'for administrators only').toBeHidden()
  })

  await test.step('search, also by repository', async () => {
    const search = page.getByPlaceholder('Search')
    await search.fill('SHOP')
    await expect.poll(names).toEqual(['shop'])
    await search.fill('blog-src')
    await expect.poll(names).toEqual(['blog'])
    await search.fill('nothing like this')
    await expect(page.getByText('No Apps Found')).toBeVisible()
    await search.fill('')
  })

  await test.step('filter and sort', async () => {
    await button(page, 'フィルター').click()
    await expect(filterItem('Error (1)')).toBeVisible()
    await filterItem('Gitea (1)').click()
    await expect.poll(names).toEqual(['legacy', 'shop'])
    await filterItem('Running (').click()
    await expect.poll(names).toEqual(['legacy'])
    await filterItem('Running (').click()
    await filterItem('Oldest').click()
    await expect.poll(names).toEqual(['shop', 'legacy'])
    await filterItem('アプリを持たないリポジトリを表示').click()
    await page.keyboard.press('Escape')
    await expect(page.getByRole('link', { name: 'unused-repo', exact: true })).toBeVisible()
  })

  await test.step('the filters are still there after visiting an app', async () => {
    await page.getByRole('link', { name: /^legacy / }).click()
    await expect(page.getByRole('heading', { name: 'Deployment' })).toBeVisible()
    await page.goBack()
    await expect.poll(names).toEqual(['shop', 'legacy'])
    await page.reload()
    await expect.poll(names).toEqual(['shop', 'legacy'])
  })
})

test('every app of a long list is reached by scrolling', async ({ page, given }) => {
  for (let i = 30; i > 0; i--) await given.app(`app-number-${i}`)

  await page.goto('/apps')
  await expect(page.getByRole('link', { name: /^app-number-1 / })).toBeVisible()
  await page.mouse.move(640, 500)
  await expect(async () => {
    await page.mouse.wheel(0, 2000)
    await expect(page.getByRole('link', { name: /^app-number-30 / })).toBeInViewport({ timeout: 200 })
  }).toPass()
})

test('the build queue shows what is being built, across apps', async ({ page, given, outside }) => {
  await given.runningApp('shop')
  const { app: other, build } = await given.failedApp('wiki-of-bob', { owner: 'bob' })
  await given.as('bob').retryCommitBuild({ applicationId: other.id, commit: build.commit })
  const running = await outside.nextBuild(other.id)

  await page.goto('/')
  await openTab(page, 'Queue')
  const rows = page.locator('a[href*="/builds/"]')
  await expect(rows).toHaveText([/wiki-of-bob$/, /wiki-of-bob$/, /shop$/])
  await rows.first().click()
  await expect(page).toHaveURL(`/apps/${other.id}/builds/${running.id}`)
  await expect(page.getByText('Building', { exact: true })).toBeVisible()
})

test('the pages of an app and its repository lead to each other', async ({ page, given }) => {
  const { app, repo } = await given.runningApp('shop')
  await page.goto(`/apps/${app.id}`)
  await page.getByRole('link', { name: 'shop-repo' }).click()
  await expect(page).toHaveURL(`/repos/${repo.id}`)
  await page.getByRole('link', { name: /^shop / }).click()
  await expect(page).toHaveURL(`/apps/${app.id}`)
  await page.goBack()
  await expect(page).toHaveURL(`/repos/${repo.id}`)
  await expect(page.getByRole('heading', { name: 'Information' })).toBeVisible()
})

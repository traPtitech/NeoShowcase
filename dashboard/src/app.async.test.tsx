import { clone } from '@bufbuild/protobuf'
import { describe, expect, it } from 'vitest'
import { ApplicationSchema, UserSchema } from '/@/api/neoshowcase/protobuf/gateway_pb'
import {
  button,
  buttonContaining,
  type Ctx,
  click,
  dialog,
  field,
  go,
  idle,
  link,
  scenario,
  settle,
  type,
  waitForNoText,
  waitForText,
} from '/@/testing/harness'

/**
 * The app on a slow or failing backend: the screen reacts to every action, a slow request hides only what it is for,
 * and data already on screen stays. `scenario` itself also fails on clicks without any reaction (SILENT_HOLD).
 */

const isActive = (el: HTMLElement) => el.dataset.active === 'true'
const isActiveTab = (el: HTMLElement) => el.className.includes('!border-primary-main')
const poll = async () => {
  const { revalidateApplication, revalidateBuilds } = await import('/@/libs/api')
  revalidateApplication('app-runtime')
  revalidateBuilds('app-runtime')
}
const search = (ctx: Ctx) => ctx.screen.querySelector('input[placeholder="Search"]') as HTMLInputElement

describe('reacts at once while data is loading', () => {
  it('metrics: the chosen metric is marked before its data arrives', async () => {
    await scenario('metrics', '/apps/app-runtime', async (ctx) => {
      await settle(ctx, () => expect(isActive(button(ctx, 'cpu'))).toBe(true))
      await idle(ctx, 300)
      const release = ctx.backend.holdMethod('getApplicationMetrics')
      click(ctx, button(ctx, 'memory'))
      await idle(ctx, 400)
      expect(isActive(button(ctx, 'memory'))).toBe(true)
      release()
      await idle(ctx, 100)
    })
  })

  for (const method of ['getApplication', 'getBuilds']) {
    it(`a slow poll (${method}) does not hold up other actions`, async () => {
      await scenario('slow poll', '/apps/app-runtime', async (ctx) => {
        await settle(ctx, () => expect(isActive(button(ctx, 'cpu'))).toBe(true))
        await idle(ctx, 300)
        const release = ctx.backend.holdMethod(method)
        await poll()
        await idle(ctx)
        click(ctx, button(ctx, 'memory'))
        await settle(ctx, () => expect(isActive(button(ctx, 'memory'))).toBe(true), 1000)
        click(ctx, link(ctx, '/apps/app-runtime/settings'))
        await waitForText(ctx, 'Delete Application')
        release()
        await idle(ctx, 100)
      })
    })
  }

  it('apps: the scope switches at once, and the list can be searched meanwhile', async () => {
    await scenario('scope', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app', 'static-app')
      const release = ctx.backend.holdMethod('getApplications')
      click(ctx, button(ctx, 'All Apps'))
      await idle(ctx, 400)
      expect(isActiveTab(button(ctx, 'All Apps'))).toBe(true)
      expect(isActiveTab(button(ctx, 'My Apps'))).toBe(false)
      expect(ctx.screen.querySelector('.opacity-50')).not.toBeNull()
      type(ctx, search(ctx), 'no such app')
      await settle(ctx, () => expect(ctx.screen.textContent).toContain('No Apps Found'), 1000)
      release()
      await settle(ctx, () => expect(ctx.screen.querySelector('.opacity-50')).toBeNull())
      type(ctx, search(ctx), '')
      await waitForText(ctx, 'runtime-app')
    })
  })
})

describe('never shows one resource as another', () => {
  it('metrics: the chart of an app does not stay on the page of the next app', async () => {
    await scenario('metrics of another app', '/apps/app-runtime', async (ctx) => {
      await settle(ctx, () => expect(isActive(button(ctx, 'cpu'))).toBe(true))
      await idle(ctx, 300)
      // a second runtime app
      const next = clone(ApplicationSchema, ctx.backend.fixtures.applications.find((a) => a.id === 'app-runtime')!)
      next.id = 'app-next'
      next.name = 'next-app'
      ctx.backend.fixtures.applications.push(next)
      const release = ctx.backend.holdMethod('getApplicationMetrics')
      go(ctx, '/apps/app-next')
      await idle(ctx, 400)
      const requested = ctx.backend.requestsTo('getApplicationMetrics').at(-1)
      expect(requested?.applicationId).toBe('app-next')
      expect(ctx.screen.querySelector('h1')?.textContent).not.toBe('next-app') // the old page stays whole
      release()
      await waitForText(ctx, 'next-app')
    })
  })
})

describe('a slow or failing detail does not hide the rest', () => {
  const pages: [string, string[]][] = [
    ['/apps', ['runtime-app', 'static-app']],
    ['/builds', ['runtime-app', 'Build at ']],
    ['/apps/app-runtime', ['Source Commit', 'Deploy Type', 'Build at ']],
    ['/apps/app-runtime/builds', ['Build at ']],
    ['/apps/app-runtime/builds/build-ok', ['Source Commit', 'Build Log']],
    ['/repos/repo-github', ['runtime-app', 'Information']],
  ]
  for (const [url, texts] of pages) {
    it(`slow commits: ${url}`, async () => {
      await scenario('slow commits', url, (ctx) => waitForText(ctx, ...texts), {
        setup: (b) => b.holdMethod('getRepositoryCommits'),
      })
    })
    it(`failing commits: ${url}`, async () => {
      await scenario('failing commits', url, (ctx) => waitForText(ctx, ...texts), {
        setup: (b) => b.failMethod('getRepositoryCommits'),
      })
    })
  }

  const withoutUser: [string, string[]][] = [
    ['/apps', ['runtime-app', 'My Apps']],
    ['/apps/app-runtime', ['Source Commit', 'Deploy Type']],
    ['/apps/app-runtime/builds/build-ok', ['Source Commit']],
    ['/repos/repo-github', ['runtime-app', 'Information']],
  ]
  for (const [url, texts] of withoutUser) {
    it(`the current user: ${url}`, async () => {
      await scenario('slow getMe', url, (ctx) => waitForText(ctx, ...texts), { setup: (b) => b.holdMethod('getMe') })
    })
  }
})

describe('a failed refetch keeps what is on screen', () => {
  it('keeps the page and the input in it, says so, and recovers', async () => {
    await scenario('failed poll', '/apps/app-runtime/settings', async (ctx) => {
      await waitForText(ctx, 'Application Name')
      await settle(ctx, () => expect(field(ctx, 'Application Name').value).toBe('runtime-app'))
      type(ctx, field(ctx, 'Application Name'), 'renamed')
      ctx.backend.failMethod('getApplication')
      await poll()
      await waitForText(ctx, '最新の情報を取得できません')
      expect(field(ctx, 'Application Name').value).toBe('renamed')
      ctx.backend.recover('getApplication')
      await poll()
      await waitForNoText(ctx, '最新の情報を取得できません')
      expect(field(ctx, 'Application Name').value).toBe('renamed')
    })
  })
})

describe('Retry brings back a page that could not be loaded', () => {
  const pages: [string, string, string][] = [
    ['/apps', 'getApplications', 'runtime-app'],
    ['/apps', 'getRepositories', 'runtime-app'],
    ['/apps/app-runtime/builds/build-ok', 'getBuild', 'Source Commit'],
  ]
  for (const [url, method, text] of pages) {
    it(`${url} (${method})`, async () => {
      await scenario(
        'retry',
        url,
        async (ctx) => {
          await waitForText(ctx, 'backend is down')
          // still down
          click(ctx, buttonContaining(ctx, 'Retry'))
          await idle(ctx, 100)
          await waitForText(ctx, 'backend is down')
          ctx.backend.recover(method)
          click(ctx, buttonContaining(ctx, 'Retry'))
          await waitForText(ctx, text)
          await waitForNoText(ctx, 'backend is down')
        },
        { setup: (b) => b.failMethod(method), expectedErrors: ['backend is down'], expectErrorView: true },
      )
    })
  }
})

describe('changes', () => {
  it('app: while one app is being stopped, another can be', async () => {
    await scenario('stop two', '/apps/app-runtime', async (ctx) => {
      await waitForText(ctx, 'Stop App')
      const next = clone(ApplicationSchema, ctx.backend.fixtures.applications.find((a) => a.id === 'app-runtime')!)
      next.id = 'app-next'
      next.name = 'next-app'
      ctx.backend.fixtures.applications.push(next)
      const release = ctx.backend.holdMethod('stopApplication')
      click(ctx, button(ctx, 'Stop App'))
      go(ctx, '/apps/app-next')
      await waitForText(ctx, 'next-app')
      await settle(ctx, () => expect(button(ctx, 'Stop App').disabled).toBe(false))
      click(ctx, button(ctx, 'Stop App'))
      await settle(ctx, () => expect(ctx.backend.requestsTo('stopApplication')).toHaveLength(2))
      release()
      await waitForText(ctx, 'Start App')
    })
  })

  it('app: a double click on Stop App stops it once', async () => {
    await scenario('stop', '/apps/app-runtime', async (ctx) => {
      await waitForText(ctx, 'Stop App')
      const release = ctx.backend.holdMethod('stopApplication')
      const stop = button(ctx, 'Stop App') as HTMLButtonElement
      stop.click()
      click(ctx, stop)
      await settle(ctx, () => expect(stop.getAttribute('aria-busy')).toBe('true'))
      expect(stop.disabled).toBe(true)
      release()
      await waitForText(ctx, 'Start App', 'アプリケーションを停止しました')
      await settle(ctx, () => expect(stop.getAttribute('aria-busy')).toBeNull())
      expect(ctx.backend.requestsTo('stopApplication')).toHaveLength(1)
    })
  })

  it('app: Stop App can be pressed again after a failure', async () => {
    await scenario('stop fails', '/apps/app-runtime', async (ctx) => {
      await waitForText(ctx, 'Stop App')
      ctx.backend.failMethod('stopApplication', 'boom', 1)
      click(ctx, button(ctx, 'Stop App'))
      await waitForText(ctx, 'アプリケーションの停止に失敗しました')
      await settle(ctx, () => expect(button(ctx, 'Stop App').getAttribute('aria-busy')).toBeNull())
      click(ctx, button(ctx, 'Stop App'))
      await waitForText(ctx, 'アプリケーションを停止しました')
    })
  })

  for (const [url, method] of [
    ['/apps/app-runtime/settings/owners', 'updateApplication'],
    ['/repos/repo-github/settings/owners', 'updateRepository'],
  ]) {
    const users = [2, 3].map((n) => `new-user-${n}`)
    const setup = (b: Ctx['backend']) => {
      for (const name of users) {
        const user = clone(UserSchema, b.fixtures.users[0])
        user.id = name
        user.name = name
        b.fixtures.users.push(user)
      }
    }
    const openDialog = async (ctx: Ctx) => {
      await waitForText(ctx, 'Add Owners')
      await settle(ctx, () => expect(buttonContaining(ctx, 'Add Owners').hasAttribute('disabled')).toBe(false))
      click(ctx, buttonContaining(ctx, 'Add Owners'))
      await settle(ctx, () => expect(dialog(ctx)?.textContent).toContain(users[1]))
    }
    const addButton = (ctx: Ctx, name: string) => {
      const label = [...(dialog(ctx) as HTMLElement).querySelectorAll('div')].find((d) => d.textContent === name)
      return label?.parentElement?.querySelector('button') as HTMLElement
    }
    const ownerIds = (ctx: Ctx) =>
      (url.startsWith('/apps')
        ? ctx.backend.fixtures.applications.find((a) => a.id === 'app-runtime')
        : ctx.backend.fixtures.repositories.find((r) => r.id === 'repo-github')
      )?.ownerIds

    it(`owners (${method}): two added in a row are both kept`, async () => {
      await scenario(
        'owners',
        url,
        async (ctx) => {
          await openDialog(ctx)
          const release = ctx.backend.holdMethod(method)
          for (const name of users) {
            click(ctx, addButton(ctx, name))
            // it leaves the candidates at once
            await settle(ctx, () => expect(dialog(ctx)?.textContent).not.toContain(name), 1000)
          }
          release()
          await settle(ctx, () => expect(ownerIds(ctx)).toEqual(expect.arrayContaining(users)))
          await idle(ctx, 200)
          for (const name of users) expect(dialog(ctx)?.textContent).not.toContain(name)
        },
        { setup },
      )
    })

    it(`owners (${method}): only the addition that fails is undone`, async () => {
      await scenario(
        'one owner fails',
        url,
        async (ctx) => {
          await openDialog(ctx)
          ctx.backend.failMethod(method, 'boom', 1)
          click(ctx, addButton(ctx, users[0]))
          click(ctx, addButton(ctx, users[1]))
          await waitForText(ctx, 'の追加に失敗しました')
          await settle(ctx, () => expect(dialog(ctx)?.textContent).toContain(users[0]))
          await settle(ctx, () => expect(ownerIds(ctx)).toContain(users[1]))
          expect(ownerIds(ctx)).not.toContain(users[0])
          expect(dialog(ctx)?.textContent).not.toContain(users[1])
        },
        { setup },
      )
    })

    it(`owners (${method}): a failed addition is undone`, async () => {
      await scenario(
        'owner fails',
        url,
        async (ctx) => {
          await openDialog(ctx)
          ctx.backend.failMethod(method, 'boom', 1)
          click(ctx, addButton(ctx, users[0]))
          await waitForText(ctx, 'の追加に失敗しました')
          await settle(ctx, () => expect(dialog(ctx)?.textContent).toContain(users[0]))
        },
        { setup },
      )
    })
  }
})

import { create } from '@bufbuild/protobuf'
import { Code } from '@connectrpc/connect'
import { describe, expect, it, vi } from 'vitest'
import {
  ApplicationGroupSchema,
  GetApplicationGroupsRequest_Scope,
  GetApplicationsRequest_Scope,
  GetRepositoriesRequest_Scope,
  Repository_AuthMethod,
  RepositorySchema,
} from '/@/api/neoshowcase/protobuf/gateway_pb'
import {
  button,
  buttonContaining,
  type Ctx,
  click,
  dialog,
  field,
  find,
  go,
  idle,
  link,
  scenario,
  settle,
  type,
  waitForNoText,
  waitForText,
} from '/@/testing/harness'

/** User flows against the in-memory backend, where Solid 2 / Kobalte 2 / Formisch integration is most fragile. */

describe('interactions', () => {
  /** Fills the create-app form from the repository step up to the URL step, choosing github-repo. */
  const fillCreateAppForm = async (ctx: Ctx, query: string) => {
    await waitForText(ctx, 'github-repo')
    click(ctx, buttonContaining(ctx, 'github-repo'))
    await settle(ctx, () => expect(window.location.search).toBe(`?${query}repositoryID=repo-github`))
    await waitForText(ctx, 'Create Application from')

    type(ctx, field(ctx, 'Application Name'), 'new-app')
    // branch: type to open the combobox, then pick the option
    const branch = await settle(ctx, () => expect(ctx.screen.querySelector('[role=combobox]')).not.toBeNull()).then(
      () => ctx.screen.querySelector<HTMLInputElement>('[role=combobox]') as HTMLInputElement,
    )
    type(ctx, branch, 'mai')
    await settle(ctx, () => expect(ctx.screen.querySelector('[role=option]')?.textContent).toBe('main'))
    const option = ctx.screen.querySelector<HTMLElement>('[role=option]') as HTMLElement
    for (const e of ['pointerdown', 'pointerup', 'click']) {
      option.dispatchEvent(new MouseEvent(e, { bubbles: true, button: 0 }))
    }
    await settle(ctx, () => expect(branch.value).toBe('main'))

    const radio = (name: string, value: string) =>
      ctx.screen.querySelector<HTMLInputElement>(`input[type=radio][name='${name}'][value='${value}']`) as HTMLElement
    click(ctx, radio('["form","config","deployConfig","type"]', 'runtime'))
    await settle(ctx, () => expect(ctx.screen.textContent).toContain('Build Type'))
    click(ctx, radio('["form","config","buildConfig","type"]', 'buildpack'))

    // step 2 -> 3
    click(ctx, button(ctx, 'Next'))
    await settle(ctx, () => expect(button(ctx, 'Create Application')).toBeTruthy())
  }

  /** Opens the filter menu next to the search box and toggles the checkbox whose label starts with `label`. */
  /** Returns the button that opens the filter menu next to the search box. */
  const filterTrigger = (ctx: Ctx): HTMLElement => {
    const search = ctx.screen.querySelector<HTMLInputElement>('input[placeholder="Search"]')
    let trigger: HTMLElement | null | undefined
    for (let el = search?.parentElement; el && !trigger; el = el.parentElement) {
      trigger = el.querySelector<HTMLElement>('button[aria-haspopup="true"]')
    }
    if (!trigger) throw new Error('no filter menu next to the search box')
    return trigger
  }

  const toggleFilter = async (ctx: Ctx, label: string) => {
    const trigger = filterTrigger(ctx)
    if (trigger.getAttribute('aria-expanded') !== 'true') {
      trigger.dispatchEvent(new KeyboardEvent('keydown', { key: 'Enter', bubbles: true }))
      ctx.flush()
    }
    const checkbox = await settle(ctx, () =>
      expect(
        [...ctx.screen.querySelectorAll('label')].find((l) => l.textContent?.trim().startsWith(label)),
      ).toBeTruthy(),
    ).then(() => [...ctx.screen.querySelectorAll('label')].find((l) => l.textContent?.trim().startsWith(label)))
    click(ctx, checkbox as HTMLElement)
  }

  /** Opens the select on the page and returns it once its options are shown. */
  const openSelect = async (ctx: Ctx): Promise<HTMLButtonElement> => {
    const trigger = ctx.screen.querySelector<HTMLButtonElement>('button[aria-haspopup=listbox]')
    if (!trigger) throw new Error('no select')
    for (const e of ['pointerdown', 'pointerup', 'click']) {
      trigger.dispatchEvent(new MouseEvent(e, { bubbles: true, button: 0 }))
    }
    await settle(ctx, () => expect(document.querySelector('[role=option]')).not.toBeNull())
    return trigger
  }

  /** Chooses the option of the open select whose text contains `text`. */
  const chooseOption = (ctx: Ctx, text: string) => {
    const option = [...document.querySelectorAll<HTMLElement>('[role=option]')].find((o) =>
      o.textContent?.includes(text),
    )
    if (!option) throw new Error(`no option containing "${text}"`)
    for (const e of ['pointerdown', 'pointerup', 'click']) {
      option.dispatchEvent(new MouseEvent(e, { bubbles: true, button: 0 }))
    }
    ctx.flush()
  }

  /** Adds empty-repo, a repository of the user without apps. */
  const addEmptyRepository = (b: Ctx['backend']) =>
    b.fixtures.repositories.push(
      create(RepositorySchema, {
        id: 'repo-empty',
        name: 'empty-repo',
        url: 'https://github.com/traPtitech/empty.git',
        htmlUrl: 'https://github.com/traPtitech/empty',
        ownerIds: [b.ids.me],
      }),
    )

  it('create app: walks the three steps and calls createApplication', async () => {
    await scenario('create app', '/apps/new', async (ctx) => {
      await fillCreateAppForm(ctx, '')
      // the form was already submitted by "Next", yet a freshly added URL row must not start out with errors
      click(ctx, button(ctx, 'Add URL'))
      const subdomain = await settle(ctx, () =>
        expect(ctx.screen.querySelector(`input[name$='"subdomain"]']`)).not.toBeNull(),
      ).then(() => ctx.screen.querySelector<HTMLInputElement>(`input[name$='"subdomain"]']`) as HTMLInputElement)
      await idle(ctx, 200)
      expect(ctx.screen.textContent).not.toContain('Please Enter Subdomain Name')
      type(ctx, subdomain, 'new-app')
      click(ctx, button(ctx, 'Create Application'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('createApplication')).toEqual([
          expect.objectContaining({
            name: 'new-app',
            refName: 'main',
            repositoryId: 'repo-github',
          }),
        ]),
      )
      // a standalone app is sent without a group, since an empty group ID names no group
      expect(ctx.backend.requestsTo('createApplication')[0].groupId).toBeUndefined()
      // navigates to the created app
      await settle(ctx, () => expect(window.location.pathname).toBe('/apps/app-new'))
      await waitForText(ctx, 'new-app')
    })
  })

  it('create app: "Add New App" of a group creates the app in that group', async () => {
    await scenario('create app in group', '/groups/group-web', async (ctx) => {
      await waitForText(ctx, 'static-app')
      click(ctx, button(ctx, 'Add New App'))
      await settle(ctx, () => expect(window.location.pathname).toBe('/apps/new'))
      await fillCreateAppForm(ctx, 'groupID=group-web&')
      click(ctx, button(ctx, 'Create Application'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('createApplication')).toEqual([
          expect.objectContaining({ name: 'new-app', groupId: 'group-web' }),
        ]),
      )
    })
  })

  it('create app: a group created from "New Group" is selected and the app is created in it', async () => {
    await scenario('create app in new group', '/apps/new', async (ctx) => {
      await fillCreateAppForm(ctx, '')
      click(ctx, button(ctx, 'Back'))
      await settle(ctx, () => button(ctx, 'New Group'))
      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      type(ctx, field(ctx, 'Group Name'), 'new-service')
      click(ctx, button(ctx, 'Create'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('createApplicationGroup')).toEqual([
          expect.objectContaining({ name: 'new-service' }),
        ]),
      )
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).toBeNull())
      const select = () => ctx.screen.querySelector<HTMLSelectElement>(`select[name='["form","groupId"]']`)
      await settle(ctx, () => expect(select()?.value).toBe('group-new'))
      expect(select()?.selectedOptions[0]?.textContent).toBe('new-service')
      // the page stays on the form, with what was filled in
      expect(window.location.pathname).toBe('/apps/new')
      expect(field(ctx, 'Application Name').value).toBe('new-app')

      click(ctx, button(ctx, 'Next'))
      await settle(ctx, () => button(ctx, 'Create Application'))
      click(ctx, button(ctx, 'Create Application'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('createApplication')).toEqual([
          expect.objectContaining({ name: 'new-app', groupId: 'group-new' }),
        ]),
      )
    })
  })

  it('create app: "Add New App" of a group the admin does not own shows that group as selected', async () => {
    await scenario(
      'create app in a group of others',
      '/apps/new?groupID=group-other&repositoryID=repo-github',
      async (ctx) => {
        await waitForText(ctx, 'Create Application from')
        const select = () => ctx.screen.querySelector<HTMLSelectElement>(`select[name='["form","groupId"]']`)
        await settle(ctx, () => expect(select()?.value).toBe('group-other'))
        expect(select()?.selectedOptions[0]?.textContent).toBe('other-service')
      },
      {
        setup: (b) =>
          b.fixtures.groups.push(
            create(ApplicationGroupSchema, { id: 'group-other', name: 'other-service', ownerIds: [b.ids.other] }),
          ),
      },
    )
  })

  it('groups: creating a group opens its page', async () => {
    await scenario('create group', '/groups', async (ctx) => {
      await waitForText(ctx, 'web-service')
      click(ctx, link(ctx, '/groups/new'))
      await waitForText(ctx, 'Create Group')
      type(ctx, field(ctx, 'Group Name'), 'new-service')
      click(ctx, button(ctx, 'Create'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('createApplicationGroup')).toEqual([
          expect.objectContaining({ name: 'new-service' }),
        ]),
      )
      await settle(ctx, () => expect(window.location.pathname).toBe('/groups/group-new'))
      await waitForText(ctx, 'new-service', 'No Apps')
    })
  })

  it('groups: a failed creation shows the error and stays on the form', async () => {
    await scenario(
      'create group fails',
      '/groups/new',
      async (ctx) => {
        await waitForText(ctx, 'Create Group')
        type(ctx, field(ctx, 'Group Name'), 'new-service')
        click(ctx, button(ctx, 'Create'))
        await waitForText(ctx, 'グループの作成に失敗しました', 'name is taken')
        await idle(ctx)
        expect(window.location.pathname).toBe('/groups/new')
      },
      { setup: (b) => b.failMethod('createApplicationGroup', 'name is taken') },
    )
  })

  it('groups list: clicking anywhere in the row of a group opens the group', async () => {
    await scenario(
      'groups row',
      '/groups',
      async (ctx) => {
        await waitForText(ctx, 'web-service', 'api-service')
        const name = [...ctx.screen.querySelectorAll<HTMLElement>('div')].findLast(
          (el) => el.textContent?.trim() === 'web-service',
        )
        if (!name) throw new Error('no name of web-service')
        // the outermost element that holds only the name of the group, i.e. the whole row
        let row = name
        while (row.parentElement && row.parentElement.textContent?.trim() === 'web-service') row = row.parentElement
        // this page does not tell the number of apps of each group
        expect(link(ctx, '/groups/group-web').textContent?.trim()).toBe('web-service')
        click(ctx, row)
        await settle(ctx, () => expect(window.location.pathname).toBe('/groups/group-web'))
      },
      {
        setup: (b) =>
          b.fixtures.groups.push(
            create(ApplicationGroupSchema, { id: 'group-api', name: 'api-service', ownerIds: [b.ids.me] }),
          ),
      },
    )
  })

  it('groups: adding an owner updates the group', async () => {
    await scenario('group owners', '/groups/group-web/settings/owners', async (ctx) => {
      await settle(ctx, () => expect(button(ctx, 'Add Owners').disabled).toBe(false))
      click(ctx, button(ctx, 'Add Owners'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      await waitForText(ctx, 'other-user')
      click(ctx, button(ctx, 'Add'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('updateApplicationGroup')).toEqual([
          expect.objectContaining({
            id: 'group-web',
            ownerIds: expect.objectContaining({ ownerIds: ['user-admin', 'user-other'] }),
          }),
        ]),
      )
    })
  })

  it('groups: each owner has a button to delete it from the owners', async () => {
    await scenario(
      'delete group owner',
      '/groups/group-web/settings/owners',
      async (ctx) => {
        await waitForText(ctx, 'admin-user', 'other-user')
        await settle(ctx, () =>
          expect(
            [...ctx.screen.querySelectorAll('button')].filter((b) => b.textContent?.trim() === 'Delete'),
          ).toHaveLength(2),
        )
        const otherRow = find(ctx, 'div', 'other-user').parentElement
        click(ctx, otherRow?.querySelector('button') as HTMLElement)
        await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
        click(ctx, button(ctx, 'Yes, Delete'))
        await settle(ctx, () =>
          expect(ctx.backend.requestsTo('updateApplicationGroup')).toEqual([
            expect.objectContaining({
              id: 'group-web',
              ownerIds: expect.objectContaining({ ownerIds: ['user-admin'] }),
            }),
          ]),
        )
      },
      {
        setup: (b) => {
          const group = b.fixtures.groups.find((g) => g.id === b.ids.groupWeb)
          group?.ownerIds.push(b.ids.other)
        },
      },
    )
  })

  it('app owners: a grouped app shows its owners without buttons to delete them', async () => {
    await scenario('grouped app owners read only', '/apps/app-static/settings/owners', async (ctx) => {
      await waitForText(ctx, 'admin-user', 'グループのオーナー設定から編集してください')
      await idle(ctx)
      expect(() => button(ctx, 'Delete')).toThrow()
    })
  })

  it('group settings: renaming the group calls updateApplicationGroup and shows the new name', async () => {
    await scenario('rename group', '/groups/group-web/settings', async (ctx) => {
      await waitForText(ctx, 'Delete Group')
      await idle(ctx)
      await settle(ctx, () => field(ctx, 'Group Name'))

      type(ctx, field(ctx, 'Group Name'), 'あ'.repeat(101))
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      click(ctx, button(ctx, 'Save'))
      await waitForText(ctx, 'Group Name must be 100 characters or less')
      expect(ctx.backend.requestsTo('updateApplicationGroup')).toHaveLength(0)

      type(ctx, field(ctx, 'Group Name'), 'renamed-service')
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      click(ctx, button(ctx, 'Save'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('updateApplicationGroup')).toEqual([
          expect.objectContaining({ id: 'group-web', name: 'renamed-service' }),
        ]),
      )
      await settle(ctx, () => expect(ctx.screen.querySelector('.h1-medium')?.textContent).toBe('renamed-service'))
    })
  })

  it('group settings: a group with apps cannot be deleted', async () => {
    await scenario('delete group with apps', '/groups/group-web/settings', async (ctx) => {
      await waitForText(ctx, 'Delete Group')
      await idle(ctx)
      expect(button(ctx, 'Delete Group').disabled).toBe(true)
    })
  })

  it('group settings: deleting an empty group calls deleteApplicationGroup and opens the group list', async () => {
    await scenario(
      'delete group',
      '/groups/group-empty/settings',
      async (ctx) => {
        await waitForText(ctx, 'Delete Group')
        await settle(ctx, () => expect(button(ctx, 'Delete Group').disabled).toBe(false))
        click(ctx, button(ctx, 'Delete Group'))
        await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
        click(ctx, button(ctx, 'Yes, Delete'))
        await settle(ctx, () =>
          expect(ctx.backend.requestsTo('deleteApplicationGroup')).toEqual([
            expect.objectContaining({ groupId: 'group-empty' }),
          ]),
        )
        await settle(ctx, () => expect(window.location.pathname).toBe('/groups'))
        await waitForNoText(ctx, 'empty-service')
      },
      {
        setup: (b) =>
          b.fixtures.groups.push(
            create(ApplicationGroupSchema, { id: 'group-empty', name: 'empty-service', ownerIds: [b.ids.me] }),
          ),
      },
    )
  })

  it('app group settings: moving an app out of its group makes it standalone', async () => {
    await scenario('move app', '/apps/app-static/settings/group', async (ctx) => {
      await waitForText(ctx, 'web-service')
      await idle(ctx)
      const trigger = await openSelect(ctx)
      chooseOption(ctx, 'なし')
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      expect(trigger.textContent).toContain('なし (単体のアプリ)')
      click(ctx, button(ctx, 'Save'))
      await settle(ctx, () => expect(ctx.backend.requestsTo('moveApplication')).toHaveLength(1))
      const [req] = ctx.backend.requestsTo('moveApplication')
      expect(req.applicationId).toBe('app-static')
      expect(req.groupId).toBeUndefined()
      // the page shows the app as moved: the link to the group it left is gone and nothing is left to save
      await settle(ctx, () => expect(ctx.screen.querySelector('a[href="/groups/group-web"]')).toBeNull())
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(true))
      expect(trigger.textContent).toContain('なし (単体のアプリ)')
    })
  })

  it('app group settings: a group created from "New Group" is selected without saving the move', async () => {
    await scenario('move app to new group', '/apps/app-static/settings/group', async (ctx) => {
      await waitForText(ctx, 'web-service')
      await idle(ctx)
      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      type(ctx, field(ctx, 'Group Name'), 'new-service')
      click(ctx, button(ctx, 'Create'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).toBeNull())
      const trigger = () => ctx.screen.querySelector<HTMLButtonElement>('button[aria-haspopup=listbox]')
      await settle(ctx, () => expect(trigger()?.textContent).toContain('new-service'))
      // the move waits for Save
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      expect(ctx.backend.requestsTo('moveApplication')).toHaveLength(0)
      // the new group is one of the options
      await openSelect(ctx)
      expect([...document.querySelectorAll('[role=option]')].map((o) => o.textContent)).toContain('new-service')
      // the next "New Group" starts from an empty name, so the same group is not sent again by mistake
      document.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
      await settle(ctx, () => expect(document.querySelector('[role=listbox]')).toBeNull())
      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      expect(field(ctx, 'Group Name').value).toBe('')
    })
  })

  it('app group settings: refetching the groups while "New Group" is open keeps the modal and its input', async () => {
    await scenario('refetch keeps new group modal', '/apps/app-static/settings/group', async (ctx) => {
      await waitForText(ctx, 'web-service')
      await idle(ctx)
      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      type(ctx, field(ctx, 'Group Name'), 'half-typed')
      const before = ctx.backend.requestsTo('getApplicationGroups').length
      // the harness reloads modules for each scenario, so the api module of this scenario is imported here
      const { revalidateMyApplicationGroups } = await import('/@/libs/api')
      revalidateMyApplicationGroups()
      await settle(ctx, () => expect(ctx.backend.requestsTo('getApplicationGroups').length).toBeGreaterThan(before))
      await idle(ctx)
      expect(document.querySelector('[role=dialog]')).not.toBeNull()
      expect(field(ctx, 'Group Name').value).toBe('half-typed')
    })
  })

  it('app group settings: cancelling "New Group" closes the modal, and the next one starts empty', async () => {
    await scenario('cancel new group', '/apps/app-static/settings/group', async (ctx) => {
      await waitForText(ctx, 'web-service')
      await idle(ctx)
      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      // an empty name shows an error
      click(ctx, button(ctx, 'Create'))
      await waitForText(ctx, 'Enter Group Name')
      click(ctx, button(ctx, 'Cancel'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).toBeNull())

      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      expect(ctx.screen.textContent).not.toContain('Enter Group Name')
      type(ctx, field(ctx, 'Group Name'), 'abandoned')
      click(ctx, button(ctx, 'Cancel'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).toBeNull())

      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      expect(field(ctx, 'Group Name').value).toBe('')
      expect(ctx.backend.requestsTo('createApplicationGroup')).toHaveLength(0)
    })
  })

  it('app group settings: a failed "New Group" shows the error and keeps the modal open', async () => {
    await scenario(
      'new group fails',
      '/apps/app-static/settings/group',
      async (ctx) => {
        await waitForText(ctx, 'web-service')
        await idle(ctx)
        click(ctx, button(ctx, 'New Group'))
        await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
        type(ctx, field(ctx, 'Group Name'), 'new-service')
        click(ctx, button(ctx, 'Create'))
        await waitForText(ctx, 'グループの作成に失敗しました', 'name is taken')
        expect(document.querySelector('[role=dialog]')).not.toBeNull()
        expect(field(ctx, 'Group Name').value).toBe('new-service')
      },
      { setup: (b) => b.failMethod('createApplicationGroup', 'name is taken') },
    )
  })

  it('app group settings: pressing Create again while "New Group" is being created sends it once', async () => {
    await scenario('new group double submit', '/apps/app-static/settings/group', async (ctx) => {
      await waitForText(ctx, 'web-service')
      await idle(ctx)
      const release = ctx.backend.holdMethod('createApplicationGroup')
      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      type(ctx, field(ctx, 'Group Name'), 'new-service')
      click(ctx, button(ctx, 'Create'))
      await settle(ctx, () => expect(ctx.backend.requestsTo('createApplicationGroup')).toHaveLength(1))
      click(ctx, button(ctx, 'Create'))
      release()
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).toBeNull())
      await idle(ctx)
      expect(ctx.backend.requestsTo('createApplicationGroup')).toHaveLength(1)
    })
  })

  it('app group settings: "New Group" cannot be closed while the group is being created', async () => {
    // a creation that finished after the modal was closed used to select its group over the user's later choice
    await scenario('new group close while creating', '/apps/app-static/settings/group', async (ctx) => {
      await waitForText(ctx, 'web-service')
      await idle(ctx)
      const release = ctx.backend.holdMethod('createApplicationGroup')
      click(ctx, button(ctx, 'New Group'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      type(ctx, field(ctx, 'Group Name'), 'new-service')
      click(ctx, button(ctx, 'Create'))
      await settle(ctx, () => expect(ctx.backend.requestsTo('createApplicationGroup')).toHaveLength(1))

      expect(button(ctx, 'Cancel').disabled).toBe(true)
      document.activeElement?.dispatchEvent(new KeyboardEvent('keydown', { key: 'Escape', bubbles: true }))
      document.body.dispatchEvent(new PointerEvent('pointerdown', { bubbles: true, button: 0 }))
      document.body.dispatchEvent(new PointerEvent('pointerup', { bubbles: true, button: 0 }))
      document.body.dispatchEvent(new MouseEvent('click', { bubbles: true, button: 0 }))
      await idle(ctx)
      expect(document.querySelector('[role=dialog]')).not.toBeNull()

      release()
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).toBeNull())
      const trigger = () => ctx.screen.querySelector<HTMLButtonElement>('button[aria-haspopup=listbox]')
      await settle(ctx, () => expect(trigger()?.textContent).toContain('new-service'))
    })
  })

  it('app group settings: a user who cannot move the app has no "New Group" button', async () => {
    await scenario(
      'new group read only',
      '/apps/app-static/settings/group',
      async (ctx) => {
        await waitForText(ctx, 'web-service')
        await idle(ctx)
        expect(button(ctx, 'Save').disabled).toBe(true)
        expect(() => button(ctx, 'New Group')).toThrow()
      },
      {
        setup: (b) => {
          b.fixtures.users[0].admin = false
          const group = b.fixtures.groups.find((g) => g.id === b.ids.groupWeb)
          if (group) group.ownerIds = [b.ids.other]
          for (const app of b.fixtures.applications) if (app.groupId === b.ids.groupWeb) app.ownerIds = [b.ids.other]
        },
      },
    )
  })

  it('app group settings: the group an app left no longer lists it', async () => {
    await scenario('move app from group page', '/groups/group-web', async (ctx) => {
      await waitForText(ctx, 'static-app')
      click(ctx, link(ctx, '/apps/app-static'))
      await settle(ctx, () => link(ctx, '/apps/app-static/settings'))
      click(ctx, link(ctx, '/apps/app-static/settings'))
      await settle(ctx, () => link(ctx, '/apps/app-static/settings/group'))
      click(ctx, link(ctx, '/apps/app-static/settings/group'))
      await settle(ctx, () => link(ctx, '/groups/group-web'))
      await idle(ctx)
      await openSelect(ctx)
      chooseOption(ctx, 'なし')
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      click(ctx, button(ctx, 'Save'))
      await settle(ctx, () => expect(ctx.backend.requestsTo('moveApplication')).toHaveLength(1))

      click(ctx, link(ctx, '/groups'))
      await settle(ctx, () => link(ctx, '/groups/group-web'))
      click(ctx, link(ctx, '/groups/group-web'))
      await waitForText(ctx, 'No Apps')
      expect(ctx.screen.textContent).not.toContain('static-app')
    })
  })

  it('app group settings: the options of a long group name are cut to the width of the select', async () => {
    await scenario(
      'long group name',
      '/apps/app-static/settings/group',
      async (ctx) => {
        await waitForText(ctx, 'あ'.repeat(100))
        await idle(ctx)
        await openSelect(ctx)
        // jsdom does not lay out the page, so the classes that bound the width stand in for measuring it
        const maxWidth = (el: Element | null | undefined) => el?.className.match(/\bmax-w-\S+/)?.[0]
        const triggerWidth = maxWidth(ctx.screen.querySelector('button[aria-haspopup=listbox]'))
        expect(triggerWidth).toMatch(/^max-w-\d+$/)
        expect(maxWidth(document.querySelector('[role=listbox]')?.parentElement)).toBe(triggerWidth)
        const long = [...document.querySelectorAll<HTMLElement>('[role=option]')].find((o) =>
          o.textContent?.includes('あ'.repeat(100)),
        )
        expect(long?.firstElementChild?.className).toMatch(/\btruncate\b/)
        expect(long?.firstElementChild?.getAttribute('title')).toBe('あ'.repeat(100))
      },
      {
        setup: (b) => {
          const group = b.fixtures.groups.find((g) => g.id === b.ids.groupWeb)
          if (group) group.name = 'あ'.repeat(100)
        },
      },
    )
  })

  // Kobalte treats the empty string as no selection, so "no group" once showed an empty select.
  it('app group settings: a standalone app shows that it is in no group', async () => {
    await scenario('standalone app group', '/apps/app-runtime/settings/group', async (ctx) => {
      await settle(ctx, () =>
        expect(ctx.screen.querySelector('button[aria-haspopup=listbox]')?.textContent).toContain('なし (単体のアプリ)'),
      )
    })
  })

  it('app owners: an app in a group sends its owner to the group settings instead of saying they are not an owner', async () => {
    await scenario('grouped app owners', '/apps/app-static/settings/owners', async (ctx) => {
      await waitForText(ctx, 'admin-user', 'web-service', 'グループのオーナー設定から編集してください')
      expect(link(ctx, '/groups/group-web/settings/owners').textContent).toContain('グループのオーナー設定')
      expect(ctx.screen.textContent).not.toContain('設定を変更するにはオーナーになる必要があります')
      expect(() => button(ctx, 'Add Owners')).toThrow()
    })
  })

  it('settings: add an SSH key through the modal', async () => {
    await scenario('add ssh key', '/settings', async (ctx) => {
      await waitForText(ctx, 'laptop')
      click(ctx, button(ctx, 'Add New SSH Key'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())

      // validation: submitting empty fields shows errors and does not call the API
      click(ctx, button(ctx, 'Add'))
      await waitForText(ctx, 'Enter Name', 'Enter SSH Public Key')
      expect(ctx.backend.requestsTo('createUserKey')).toHaveLength(0)

      type(ctx, field(ctx, 'Name'), 'desktop')
      type(ctx, field(ctx, 'Key'), 'ssh-ed25519 AAAAdesktop')
      // the errors are cleared by revalidation, which re-enables the (invalid-disabled) submit button
      await settle(ctx, () => expect(button(ctx, 'Add').disabled).toBe(false))
      click(ctx, button(ctx, 'Add'))

      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('createUserKey')).toEqual([
          expect.objectContaining({ name: 'desktop', publicKey: 'ssh-ed25519 AAAAdesktop' }),
        ]),
      )
      // dialog closes and the list is revalidated
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).toBeNull())
      await waitForText(ctx, 'desktop')
    })
  })

  it('settings: cancelling the modal closes it', async () => {
    await scenario('cancel ssh key', '/settings', async (ctx) => {
      await waitForText(ctx, 'laptop')
      click(ctx, button(ctx, 'Add New SSH Key'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      click(ctx, button(ctx, 'Cancel'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).toBeNull())
      expect(ctx.backend.requestsTo('createUserKey')).toHaveLength(0)
    })
  })

  it('group settings: a user who does not own the group cannot change it', async () => {
    await scenario(
      'group of others',
      '/groups/group-web/settings',
      async (ctx) => {
        await waitForText(ctx, 'Delete Group')
        await idle(ctx)
        expect(button(ctx, 'Save').disabled).toBe(true)
        expect(button(ctx, 'Delete Group').disabled).toBe(true)
        expect(field(ctx, 'Group Name').readOnly).toBe(true)

        click(ctx, link(ctx, '/groups/group-web/settings/owners'))
        await settle(ctx, () => button(ctx, 'Add Owners'))
        await idle(ctx)
        expect(button(ctx, 'Add Owners').disabled).toBe(true)
      },
      {
        setup: (b) => {
          b.fixtures.users[0].admin = false
          const group = b.fixtures.groups.find((g) => g.id === b.ids.groupWeb)
          if (group) group.ownerIds = [b.ids.other]
          // an empty group could be deleted by its owners, so only ownership keeps Delete Group disabled
          for (const app of b.fixtures.applications) if (app.groupId === b.ids.groupWeb) app.groupId = undefined
        },
      },
    )
  })

  it('app owners: adding an owner to a standalone app updates the app', async () => {
    await scenario('standalone app owners', '/apps/app-runtime/settings/owners', async (ctx) => {
      await settle(ctx, () => expect(button(ctx, 'Add Owners').disabled).toBe(false))
      click(ctx, button(ctx, 'Add Owners'))
      await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
      await waitForText(ctx, 'other-user')
      click(ctx, button(ctx, 'Add'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('updateApplication')).toEqual([
          expect.objectContaining({
            id: 'app-runtime',
            ownerIds: expect.objectContaining({ ownerIds: ['user-admin', 'user-other'] }),
          }),
        ]),
      )
    })
  })

  it('app owners: deleting an owner of a standalone app updates the app', async () => {
    await scenario(
      'delete standalone app owner',
      '/apps/app-runtime/settings/owners',
      async (ctx) => {
        await waitForText(ctx, 'admin-user', 'other-user')
        const otherRow = find(ctx, 'div', 'other-user').parentElement
        click(ctx, otherRow?.querySelector('button') as HTMLElement)
        await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
        click(ctx, button(ctx, 'Yes, Delete'))
        await settle(ctx, () =>
          expect(ctx.backend.requestsTo('updateApplication')).toEqual([
            expect.objectContaining({
              id: 'app-runtime',
              ownerIds: expect.objectContaining({ ownerIds: ['user-admin'] }),
            }),
          ]),
        )
      },
      {
        setup: (b) => {
          const app = b.fixtures.applications.find((a) => a.id === b.ids.appRuntime)
          app?.ownerIds.push(b.ids.other)
        },
      },
    )
  })

  it('app general settings: rename enables Save and calls updateApplication', async () => {
    await scenario('rename app', '/apps/app-runtime/settings', async (ctx) => {
      await waitForText(ctx, 'Branch')
      await idle(ctx)
      expect(button(ctx, 'Save').disabled).toBe(true)

      await settle(ctx, () => field(ctx, 'Application Name'))
      type(ctx, field(ctx, 'Application Name'), 'renamed-app')
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      click(ctx, button(ctx, 'Save'))

      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('updateApplication')).toEqual([
          expect.objectContaining({ id: 'app-runtime', name: 'renamed-app' }),
        ]),
      )
      // refetch brings the new name into the header and resets the form (Save disabled again)
      await waitForText(ctx, 'renamed-app')
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(true))
    })
  })

  it('app general settings: renaming an app in a group succeeds', async () => {
    await scenario('rename grouped app', '/apps/app-static/settings', async (ctx) => {
      await waitForText(ctx, 'Branch')
      await idle(ctx)
      await settle(ctx, () => field(ctx, 'Application Name'))
      type(ctx, field(ctx, 'Application Name'), 'renamed-static')
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      click(ctx, button(ctx, 'Save'))

      await settle(ctx, () => expect(ctx.backend.requestsTo('updateApplication')).toHaveLength(1))
      // owners of an app in a group belong to the group, so settings forms must not send them
      expect(ctx.backend.requestsTo('updateApplication')[0].ownerIds).toBeUndefined()
      await waitForText(ctx, 'renamed-static')
    })
  })

  it('app env vars: typing into the trailing empty row appends another empty row', async () => {
    await scenario('env vars rows', '/apps/app-runtime/settings/envVars', async (ctx) => {
      await waitForText(ctx, 'FOO', 'bar')
      const keyInputs = () => [...ctx.screen.querySelectorAll<HTMLInputElement>(`input[name$='"key"]']`)]
      await idle(ctx)
      const before = keyInputs().length // FOO, NS_APP_ID (system) and the trailing empty row

      type(ctx, keyInputs().at(-1) as HTMLInputElement, 'NEW_KEY')
      await settle(ctx, () => expect(keyInputs()).toHaveLength(before + 1))
      expect(keyInputs().at(-1)?.value).toBe('')

      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      click(ctx, button(ctx, 'Save'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('setEnvVar')).toEqual([
          expect.objectContaining({ applicationId: 'app-runtime', key: 'NEW_KEY' }),
        ]),
      )
    })
  })

  it('apps list: the search box narrows the list', async () => {
    await scenario('apps filter', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app', 'static-app')
      const search = ctx.screen.querySelector<HTMLInputElement>('input[placeholder="Search"]')
      if (!search) throw new Error('no search box')
      type(ctx, search, 'static')
      await waitForNoText(ctx, 'broken-app')
      await waitForText(ctx, 'static-app')
      expect(search.value).toBe('static')

      type(ctx, search, 'zzz')
      await waitForText(ctx, 'No Apps Found')

      type(ctx, search, '')
      await waitForText(ctx, 'runtime-app', 'static-app')
    })
  })

  it('apps list and repos list: the search box ignores the case of letters', async () => {
    await scenario(
      'search case',
      '/apps',
      async (ctx) => {
        await waitForText(ctx, 'runtime-app', 'Static-App')
        const search = () => {
          const el = ctx.screen.querySelector<HTMLInputElement>('input[placeholder="Search"]')
          if (!el) throw new Error('no search box')
          return el
        }
        type(ctx, search(), 'STATIC')
        await waitForNoText(ctx, 'runtime-app')
        await waitForText(ctx, 'Static-App')

        type(ctx, search(), 'static-app')
        await waitForNoText(ctx, 'runtime-app')
        await waitForText(ctx, 'Static-App')

        // by the name of the group, which also has capital letters
        type(ctx, search(), 'web-service')
        await waitForNoText(ctx, 'runtime-app')
        await waitForText(ctx, 'Static-App')

        click(ctx, link(ctx, '/repos'))
        await settle(ctx, () => expect(window.location.pathname).toBe('/repos'))
        await waitForText(ctx, 'github-repo', 'Gitea-Repo')
        type(ctx, search(), 'gitea')
        await waitForNoText(ctx, 'github-repo')
        await waitForText(ctx, 'Gitea-Repo')
      },
      {
        setup: (b) => {
          const app = b.fixtures.applications.find((a) => a.id === b.ids.appStatic)
          if (app) app.name = 'Static-App'
          const group = b.fixtures.groups.find((g) => g.id === b.ids.groupWeb)
          if (group) group.name = 'Web-Service'
          const repo = b.fixtures.repositories.find((r) => r.id === b.ids.repoGitea)
          if (repo) repo.name = 'Gitea-Repo'
        },
      },
    )
  })

  it('apps list: apps are listed under their group, and standalone apps without a heading', async () => {
    await scenario('apps by group', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app', 'static-app', 'broken-app')
      const group = ctx.screen.querySelector<HTMLElement>('section[aria-label="web-service"]')
      if (!group) throw new Error('no section of the group')
      expect(group.querySelector('a[href="/groups/group-web"]')).not.toBeNull()
      expect(group.querySelector('a[href="/apps/app-static"]')).not.toBeNull()
      expect(group.querySelector('a[href="/apps/app-runtime"]')).toBeNull()
      expect(group.textContent).toContain('1 apps')

      for (const app of ['app-runtime', 'app-error']) {
        expect(link(ctx, `/apps/${app}`).closest('section')).toBeNull()
      }
      // repositories are not headings any more; each app tells its repository
      expect(ctx.screen.querySelector('a[href^="/repos/"]')).toBeNull()
      expect(link(ctx, '/apps/app-runtime').textContent).toContain('github-repo')
      expect(link(ctx, '/apps/app-static').textContent).toContain('github-repo')
      expect(link(ctx, '/apps/app-error').textContent).toContain('gitea-repo')
    })
  })

  it('apps list: searching by a group name lists the apps of the group', async () => {
    await scenario('apps search by group', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app', 'static-app')
      const search = ctx.screen.querySelector<HTMLInputElement>('input[placeholder="Search"]')
      if (!search) throw new Error('no search box')
      type(ctx, search, 'web-serv')
      await waitForNoText(ctx, 'runtime-app')
      await waitForText(ctx, 'static-app')
    })
  })

  it('apps list: searching by a repository name lists the apps of the repository', async () => {
    await scenario('apps search by repo', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app', 'broken-app')
      const search = ctx.screen.querySelector<HTMLInputElement>('input[placeholder="Search"]')
      if (!search) throw new Error('no search box')
      type(ctx, search, 'gitea')
      await waitForNoText(ctx, 'runtime-app')
      await waitForText(ctx, 'broken-app')
    })
  })

  it('apps list: the status and origin filters narrow the list', async () => {
    await scenario('apps status filter', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app', 'static-app', 'broken-app')
      // broken-app is the only app that is not running
      await toggleFilter(ctx, 'Idle')
      await waitForNoText(ctx, 'broken-app')
      await waitForText(ctx, 'runtime-app', 'static-app')

      await toggleFilter(ctx, 'Idle')
      await waitForText(ctx, 'broken-app')
      await toggleFilter(ctx, 'GitHub')
      await waitForNoText(ctx, 'runtime-app')
      await waitForNoText(ctx, 'static-app')
      await waitForText(ctx, 'broken-app')
    })
  })

  it('apps list: choosing "Oldest" lists the apps in the reverse order', async () => {
    await scenario('apps sort', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app', 'static-app', 'broken-app')
      const order = () =>
        [...ctx.screen.querySelectorAll<HTMLAnchorElement>('a[href^="/apps/app-"]')].map((a) => a.getAttribute('href'))
      // broken-app is the newest, then static-app, then runtime-app
      expect(order()).toEqual(['/apps/app-error', '/apps/app-static', '/apps/app-runtime'])

      await toggleFilter(ctx, 'Oldest')
      await settle(ctx, () => expect(order()).toEqual(['/apps/app-runtime', '/apps/app-static', '/apps/app-error']))
    })
  })

  it('apps list: the filter menu counts the apps left by the other filter', async () => {
    await scenario('apps filter counts', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app', 'static-app', 'broken-app')
      const filteredMark = () => filterTrigger(ctx).querySelector('.bg-primary-main')
      expect(filteredMark()).toBeNull()

      // runtime-app (Running) and static-app (Serving) come from GitHub, broken-app (Idle) from Gitea
      await toggleFilter(ctx, 'Idle')
      await waitForText(ctx, 'Running (1)', 'Serving (1)', 'Idle (1)', 'GitHub (2)', 'Gitea (0)')
      await settle(ctx, () => expect(filteredMark()).not.toBeNull())

      await toggleFilter(ctx, 'Idle')
      await waitForText(ctx, 'Gitea (1)')
      await settle(ctx, () => expect(filteredMark()).toBeNull())

      // the counts by origin follow only the status filter, so GitHub keeps its count when unchecked
      await toggleFilter(ctx, 'GitHub')
      await waitForText(ctx, 'Running (0)', 'Serving (0)', 'Idle (1)', 'GitHub (2)', 'Gitea (1)')
    })
  })

  it('apps list: "All Apps" leaves out apps of repositories the user cannot see', async () => {
    await scenario(
      'apps public scope',
      '/apps',
      async (ctx) => {
        await waitForText(ctx, 'runtime-app', 'broken-app')
        click(ctx, buttonContaining(ctx, 'All Apps'))
        await settle(ctx, () =>
          expect(ctx.backend.requestsTo('getRepositories').at(-1)?.scope).toBe(GetRepositoriesRequest_Scope.PUBLIC),
        )
        await waitForNoText(ctx, 'broken-app')
        await waitForText(ctx, 'runtime-app', 'static-app')
      },
      {
        // the mock backend ignores the scope of getRepositories: leave the repository of broken-app out of every scope
        setup: (b) => {
          b.fixtures.repositories = b.fixtures.repositories.filter((r) => r.id !== b.ids.repoGitea)
        },
      },
    )
  })

  it('apps list: each scope tab asks for the repositories, apps and groups it lists', async () => {
    await scenario('apps scope requests', '/apps', async (ctx) => {
      const lastScopes = () => ({
        repositories: ctx.backend.requestsTo('getRepositories').at(-1)?.scope,
        applications: ctx.backend.requestsTo('getApplications').at(-1)?.scope,
        groups: ctx.backend.requestsTo('getApplicationGroups').at(-1)?.scope,
      })
      await waitForText(ctx, 'runtime-app')
      expect(lastScopes()).toEqual({
        repositories: GetRepositoriesRequest_Scope.PUBLIC,
        applications: GetApplicationsRequest_Scope.MINE,
        groups: GetApplicationGroupsRequest_Scope.ALL,
      })

      click(ctx, find(ctx, 'button', 'All Apps'))
      await settle(ctx, () =>
        expect(lastScopes()).toEqual({
          repositories: GetRepositoriesRequest_Scope.PUBLIC,
          applications: GetApplicationsRequest_Scope.ALL,
          groups: GetApplicationGroupsRequest_Scope.ALL,
        }),
      )

      click(ctx, buttonContaining(ctx, 'All Apps (admin)'))
      await settle(ctx, () =>
        expect(lastScopes()).toEqual({
          repositories: GetRepositoriesRequest_Scope.ALL,
          applications: GetApplicationsRequest_Scope.ALL,
          groups: GetApplicationGroupsRequest_Scope.ALL,
        }),
      )
    })
  })

  it('apps list: the scope tabs choose the apps to list', async () => {
    await scenario('apps scope', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app')
      expect(ctx.backend.requestsTo('getApplications').at(-1)?.scope).toBe(GetApplicationsRequest_Scope.MINE)
      click(ctx, buttonContaining(ctx, 'All Apps (admin)'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('getApplications').at(-1)?.scope).toBe(GetApplicationsRequest_Scope.ALL),
      )
      await waitForText(ctx, 'runtime-app', 'static-app', 'broken-app')
    })
  })

  it('repos list: lists repositories, also those without apps, with the way to create an app from each', async () => {
    await scenario(
      'repos list',
      '/apps',
      async (ctx) => {
        await waitForText(ctx, 'runtime-app')
        click(ctx, link(ctx, '/repos'))
        await settle(ctx, () => expect(window.location.pathname).toBe('/repos'))
        await waitForText(ctx, 'github-repo', 'gitea-repo', 'empty-repo')
        expect(link(ctx, '/repos/repo-empty').textContent).toContain('empty-repo')
        expect(link(ctx, '/apps/new?repositoryID=repo-empty')).toBeTruthy()
      },
      { setup: addEmptyRepository },
    )
  })

  it('repos list: each repository tells the number of its apps', async () => {
    await scenario(
      'repos app counts',
      '/repos',
      async (ctx) => {
        await waitForText(ctx, 'github-repo', 'gitea-repo', 'empty-repo')
        const row = (id: string) => link(ctx, `/repos/${id}`).parentElement?.textContent
        await settle(ctx, () => expect(row('repo-github')).toContain('2 apps'))
        expect(row('repo-gitea')).toContain('1 apps')
        expect(row('repo-empty')).toContain('0 apps')
        // apps of other users count too, not only the apps of the user
        expect(ctx.backend.requestsTo('getApplications').map((r) => r.scope)).toEqual([
          GetApplicationsRequest_Scope.ALL,
        ])
      },
      { setup: addEmptyRepository },
    )
  })

  // jsdom has no layout, so this test cannot see that the link of the repository covers the empty parts of the row
  // or that "Add New App" sits above that link. Both are checked by hand in a browser.
  it('repos list: clicking anywhere in the row of a repository opens it, and "Add New App" opens the create form', async () => {
    await scenario('repos row', '/repos', async (ctx) => {
      await waitForText(ctx, 'github-repo')
      const count = await settle(ctx, () => find(ctx, 'div', '2 apps')).then(() => find(ctx, 'div', '2 apps'))
      click(ctx, count)
      await settle(ctx, () => expect(window.location.pathname).toBe('/repos/repo-github'))

      window.history.back()
      await settle(ctx, () => expect(window.location.pathname).toBe('/repos'))
      await waitForText(ctx, 'github-repo')
      const addApp = await settle(ctx, () => link(ctx, '/apps/new?repositoryID=repo-github')).then(() =>
        link(ctx, '/apps/new?repositoryID=repo-github'),
      )
      click(ctx, addApp.querySelector('button') as HTMLElement)
      await settle(ctx, () =>
        expect(`${window.location.pathname}${window.location.search}`).toBe('/apps/new?repositoryID=repo-github'),
      )
    })
  })

  it('apps list: clicking anywhere in the heading of a group opens the group', async () => {
    await scenario('apps group heading', '/apps', async (ctx) => {
      await waitForText(ctx, 'static-app')
      const group = ctx.screen.querySelector<HTMLElement>('section[aria-label="web-service"]')
      const count = [...(group?.querySelectorAll<HTMLElement>('div') ?? [])].find((el) => el.textContent === '1 apps')
      if (!count) throw new Error('no app count in the heading of web-service')
      click(ctx, count)
      await settle(ctx, () => expect(window.location.pathname).toBe('/groups/group-web'))
    })
  })

  it('repos list: the search box and the origin filter narrow the list', async () => {
    await scenario('repos filter', '/repos', async (ctx) => {
      await waitForText(ctx, 'github-repo', 'gitea-repo')
      const search = ctx.screen.querySelector<HTMLInputElement>('input[placeholder="Search"]')
      if (!search) throw new Error('no search box')
      type(ctx, search, 'gitea')
      await waitForNoText(ctx, 'github-repo')
      await waitForText(ctx, 'gitea-repo')

      type(ctx, search, '')
      await waitForText(ctx, 'github-repo', 'gitea-repo')
      await toggleFilter(ctx, 'GitHub')
      await waitForNoText(ctx, 'github-repo')
      await waitForText(ctx, 'gitea-repo')
    })
  })

  it('repos list: repositories are listed in name order', async () => {
    await scenario(
      'repos order',
      '/repos',
      async (ctx) => {
        await waitForText(ctx, 'github-repo', 'gitea-repo', 'empty-repo')
        const hrefs = [...ctx.screen.querySelectorAll<HTMLAnchorElement>('a[href^="/repos/repo-"]')].map((a) =>
          a.getAttribute('href'),
        )
        // the fixtures hold github-repo, gitea-repo and then empty-repo
        expect([...new Set(hrefs)]).toEqual(['/repos/repo-empty', '/repos/repo-gitea', '/repos/repo-github'])
      },
      { setup: addEmptyRepository },
    )
  })

  it('repos list: the scope tabs choose the scope of getRepositories', async () => {
    await scenario('repos scope', '/repos', async (ctx) => {
      await waitForText(ctx, 'github-repo')
      expect(ctx.backend.requestsTo('getRepositories').at(-1)?.scope).toBe(GetRepositoriesRequest_Scope.MINE)
      click(ctx, buttonContaining(ctx, 'All Repositories'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('getRepositories').at(-1)?.scope).toBe(GetRepositoriesRequest_Scope.PUBLIC),
      )
    })
  })

  it('repo page: links back to the repository list', async () => {
    await scenario('repo back link', '/repos/repo-github', async (ctx) => {
      await waitForText(ctx, 'github-repo')
      // the header also links to /repos: look at the back link of the Nav
      await settle(ctx, () =>
        expect(ctx.screen.querySelector('a:has(.i-material-symbols\\:arrow-back)')?.getAttribute('href')).toBe(
          '/repos',
        ),
      )
    })
  })

  it('repo settings: deleting a repository without apps calls deleteRepository and opens the repository list', async () => {
    await scenario(
      'delete repo',
      '/repos/repo-empty/settings',
      async (ctx) => {
        await waitForText(ctx, 'Delete Repository')
        await settle(ctx, () => expect(button(ctx, 'Delete Repository').disabled).toBe(false))
        click(ctx, button(ctx, 'Delete Repository'))
        await settle(ctx, () => expect(document.querySelector('[role=dialog]')).not.toBeNull())
        click(ctx, button(ctx, 'Yes, Delete'))
        await settle(ctx, () =>
          expect(ctx.backend.requestsTo('deleteRepository')).toEqual([
            expect.objectContaining({ repositoryId: 'repo-empty' }),
          ]),
        )
        await settle(ctx, () => expect(window.location.pathname).toBe('/repos'))
      },
      { setup: addEmptyRepository },
    )
  })

  it('tooltip: shows its content on focus of a disabled button', async () => {
    // "Save" is disabled for a non-owner; admin-user owns runtime-app, but not broken-app (admins still pass isOwner),
    // so use the env var system row, whose inputs carry a tooltip.
    await scenario('tooltip', '/apps/app-runtime/settings/envVars', async (ctx) => {
      await waitForText(ctx, 'NS_APP_ID')
      const wrapper = ctx.screen.querySelector<HTMLElement>('input[disabled]')?.closest('span')
      if (!wrapper) throw new Error('no tooltip trigger around the disabled system variable input')
      wrapper.focus()
      wrapper.dispatchEvent(new FocusEvent('focus'))
      wrapper.dispatchEvent(new PointerEvent('pointermove', { bubbles: true, pointerType: 'mouse' }))
      await settle(ctx, () =>
        expect(document.querySelector('[role=tooltip]')?.textContent).toContain('システム環境変数'),
      )
    })
  })

  it('navigation: clicking a link changes the route client-side', async () => {
    await scenario('navigate', '/apps', async (ctx) => {
      await waitForText(ctx, 'runtime-app')
      click(ctx, link(ctx, '/apps/app-runtime'))
      await settle(ctx, () => expect(window.location.pathname).toBe('/apps/app-runtime'))
      await waitForText(ctx, 'Branch Resolution')
    })
  })

  it('app page: container logs are loaded and streamed', async () => {
    await scenario('container log', '/apps/app-runtime', async (ctx) => {
      await waitForText(ctx, 'previous log line', 'streamed line 1', 'streamed line 2')
      // leaving the page aborts the stream without errors (checked by scenario)
      click(ctx, link(ctx, '/apps'))
      await settle(ctx, () => expect(window.location.pathname).toBe('/apps'))
      await waitForText(ctx, 'static-app')
    })
  })

  it('app page: "Load more" prepends older container logs and keeps the loaded ones', async () => {
    await scenario('container log load more', '/apps/app-runtime', async (ctx) => {
      await waitForText(ctx, 'previous log line', 'streamed line 1', 'streamed line 2')
      click(ctx, button(ctx, 'Load more'))
      await waitForText(ctx, 'older log line 1', 'previous log line', 'streamed line 1', 'streamed line 2')
      click(ctx, button(ctx, 'Load more'))
      await waitForText(ctx, 'older log line 2', 'older log line 1', 'previous log line', 'streamed line 2')
      // the page revalidates the app every 10s; the loaded logs must survive it
      // (imported after mount: the harness resets modules per scenario, so a top-level import targets a stale cache;
      // the short timeout makes sure this revalidation, not the page's own 10s poll, is what we observe)
      const { revalidateApplication } = await import('/@/libs/api')
      const fetched = ctx.backend.requestsTo('getApplication').length
      revalidateApplication('app-runtime')
      await settle(ctx, () => expect(ctx.backend.requestsTo('getApplication').length).toBeGreaterThan(fetched), 2_000)
      await idle(ctx, 200)
      for (const t of ['older log line 2', 'older log line 1', 'previous log line', 'streamed line 1']) {
        expect(ctx.screen.textContent).toContain(t)
      }
      // each request continues from the oldest line loaded so far
      const befores = ctx.backend.requestsTo('getOutput').map((r) => (r.before as { seconds: bigint }).seconds)
      expect(befores).toHaveLength(3)
      expect(befores[1]).toBe(befores[0] - 60n)
      expect(befores[2]).toBe(befores[1] - 60n)
    })
  })

  it('app page: a "Load more" response of an earlier visit does not leak into a later visit of the same app', async () => {
    await scenario('container log stale load more', '/apps/app-runtime', async (ctx) => {
      // client-side navigation that reuses the app page (as Back/Forward between apps does)
      const go = (path: string) => {
        window.history.pushState(null, '', path)
        window.dispatchEvent(new PopStateEvent('popstate'))
      }
      await waitForText(ctx, 'previous log line', 'streamed line 1')
      const release = ctx.backend.holdNext('getOutput')
      click(ctx, button(ctx, 'Load more'))
      await settle(ctx, () => expect(ctx.backend.requestsTo('getOutput')).toHaveLength(2))

      go('/apps/app-error')
      await waitForText(ctx, 'broken-app', 'older log line 2')
      go('/apps/app-runtime')
      await waitForText(ctx, 'runtime-app', 'older log line 3')

      release() // the held response ('older log line 1', for the first visit) arrives now
      await idle(ctx, 200)
      expect(ctx.screen.textContent).not.toContain('older log line 1')
      expect(button(ctx, 'Load more').disabled).toBe(false)
    })
  })

  it('app page: the container log stream reconnects after it breaks, without repeating lines', async () => {
    await scenario(
      'container log reconnect',
      '/apps/app-runtime',
      async (ctx) => {
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
        try {
          ctx.backend.dropOutputStream(1)
          await waitForText(ctx, 'previous log line', 'streamed line 2')
          await settle(ctx, () => expect(ctx.backend.requestsTo('getOutputStream')).toHaveLength(1))
          await vi.advanceTimersByTimeAsync(3000)
          await settle(ctx, () => expect(ctx.backend.requestsTo('getOutputStream')).toHaveLength(2))
          await vi.advanceTimersByTimeAsync(0)
          ctx.flush()
        } finally {
          vi.useRealTimers()
        }
        await idle(ctx, 100)
        // the second connection resends both lines (the mock ignores `begin`): each is shown once
        const count = (text: string) => (ctx.screen.textContent ?? '').split(text).length - 1
        expect(count('streamed line 1')).toBe(1)
        expect(count('streamed line 2')).toBe(1)
        // it resumes from the last line received
        const second = ctx.backend.requestsTo('getOutputStream')[1] as { begin: { seconds: bigint } }
        expect(second.begin.seconds).toBe(BigInt(Date.parse('2024-01-02T00:00:02Z') / 1000))
      },
      { expectedErrors: ['stream broke'] },
    )
  })

  it('build page: a running build streams its log', async () => {
    await scenario('build log stream', '/apps/app-static/builds/build-running', async (ctx) => {
      await waitForText(ctx, 'streamed build line 1')
    })
  })

  it('build page: a still-queued build keeps retrying its log stream until it starts', async () => {
    await scenario(
      'queued build log',
      '/apps/app-static/builds/build-running',
      async (ctx) => {
        // "build not started yet" is expected for a queued build and must not surface as an error
        await waitForText(ctx, 'streamed build line 1')
        expect(ctx.backend.requestsTo('getBuildLogStream').length).toBeGreaterThanOrEqual(2)
      },
      { setup: (b) => b.failMethod('getBuildLogStream', 'build not started yet', 1, Code.FailedPrecondition) },
    )
  })

  it('repo settings: rename calls updateRepository', async () => {
    await scenario('rename repo', '/repos/repo-github/settings', async (ctx) => {
      await waitForText(ctx, 'github-repo')
      await idle(ctx)
      await settle(ctx, () => field(ctx, 'Repository Name'))
      const name = field(ctx, 'Repository Name')
      type(ctx, name, 'renamed-repo')
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      click(ctx, button(ctx, 'Save'))
      await settle(ctx, () =>
        expect(ctx.backend.requestsTo('updateRepository')).toEqual([
          expect.objectContaining({ id: 'repo-github', name: 'renamed-repo' }),
        ]),
      )
      await waitForText(ctx, 'renamed-repo')
    })
  })

  it('app urls: "Add More" appends a website row and Save sends all websites', async () => {
    await scenario('add website', '/apps/app-runtime/settings/urls', async (ctx) => {
      await waitForText(ctx, '8080')
      await idle(ctx)
      const rows = () => ctx.screen.querySelectorAll(`input[name$='"subdomain"]']`).length
      const before = rows()
      click(ctx, button(ctx, 'Add More'))
      await settle(ctx, () => expect(rows()).toBe(before + 1))
      const inputs = [...ctx.screen.querySelectorAll<HTMLInputElement>(`input[name$='"subdomain"]']`)]
      type(ctx, inputs.at(-1) as HTMLInputElement, 'second')
      await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
      click(ctx, button(ctx, 'Save'))
      await settle(ctx, () => expect(ctx.backend.requestsTo('updateApplication')).toHaveLength(1))
      const [req] = ctx.backend.requestsTo('updateApplication') as { websites?: { websites: { fqdn: string }[] } }[]
      expect(req.websites?.websites.map((w) => w.fqdn)).toEqual(['runtime-app.trap.show', 'second.trap.show'])
    })
  })

  describe('state bound to the previous resource after the route param changes', () => {
    // Route components are reused across param changes, so anything captured for one resource must not
    // carry over to the next.
    it('app general settings: an open delete confirmation does not delete another app', async () => {
      await scenario('delete app retarget', '/apps/app-runtime/settings', async (ctx) => {
        await settle(ctx, () => button(ctx, 'Delete Application'))
        await idle(ctx)
        click(ctx, button(ctx, 'Delete Application'))
        await settle(ctx, () => expect(dialog(ctx)).not.toBeNull())

        go(ctx, '/apps/app-static/settings')
        await settle(ctx, () => expect(field(ctx, 'Application Name').value).toBe('static-app'))
        await idle(ctx)
        // the confirmation was for runtime-app: it is gone, and nothing deletes static-app in its place
        const confirm = [...ctx.screen.querySelectorAll<HTMLElement>('button')].find(
          (b) => b.textContent?.trim() === 'Yes, Delete',
        )
        if (confirm) click(ctx, confirm)
        await idle(ctx)
        expect(ctx.backend.requestsTo('deleteApplication')).toEqual([])
        expect(dialog(ctx)).toBeNull()
      })
    })

    it('repo general settings: an open delete confirmation does not delete another repo', async () => {
      await scenario(
        'delete repo retarget',
        '/repos/repo-github/settings',
        async (ctx) => {
          await settle(ctx, () => expect(button(ctx, 'Delete Repository').disabled).toBe(false))
          click(ctx, button(ctx, 'Delete Repository'))
          await settle(ctx, () => expect(dialog(ctx)).not.toBeNull())

          go(ctx, '/repos/repo-gitea/settings')
          await settle(ctx, () => expect(field(ctx, 'Repository Name').value).toBe('gitea-repo'))
          await idle(ctx)
          const confirm = [...ctx.screen.querySelectorAll<HTMLElement>('button')].find(
            (b) => b.textContent?.trim() === 'Yes, Delete',
          )
          if (confirm) click(ctx, confirm)
          await idle(ctx)
          expect(ctx.backend.requestsTo('deleteRepository')).toEqual([])
          expect(dialog(ctx)).toBeNull()
        },
        // a repository can only be deleted once it has no applications
        { setup: (b) => b.fixtures.applications.splice(0) },
      )
    })

    it('repo authorization: a key generated for one repo does not land in another repo', async () => {
      await scenario(
        'generated key retarget',
        '/repos/repo-gitea/settings/authorization',
        async (ctx) => {
          await settle(ctx, () => buttonContaining(ctx, '専用公開鍵を生成する'))
          await idle(ctx)
          const release = ctx.backend.holdMethod('generateKeyPair')
          click(ctx, buttonContaining(ctx, '専用公開鍵を生成する'))
          await settle(ctx, () => expect(ctx.backend.requestsTo('generateKeyPair')).toHaveLength(1))

          // the response for gitea-repo arrives after moving to github-repo
          go(ctx, '/repos/repo-github/settings/authorization')
          await settle(ctx, () => expect(field(ctx, 'Repository URL').value).toContain('NeoShowcase'))
          release()
          await idle(ctx, 100)
          expect(ctx.screen.textContent).not.toContain('(このリポジトリ専用)')
          expect(field(ctx, 'Repository URL').closest('form')?.textContent).toContain('NeoShowcase全体共通')
          expect(button(ctx, 'Save').disabled).toBe(true)

          // a key generated for github-repo stays with github-repo
          click(ctx, buttonContaining(ctx, '専用公開鍵を生成する'))
          await waitForText(ctx, 'ssh-ed25519 AAAAgenerated')
          go(ctx, '/repos/repo-gitea/settings/authorization')
          await settle(ctx, () => expect(field(ctx, 'Repository URL').value).toContain('gitea-repo'))
          await idle(ctx)
          expect(ctx.screen.textContent).not.toContain('(このリポジトリ専用)')
          await waitForNoText(ctx, 'ssh-ed25519 AAAAgenerated')
        },
        {
          setup: (b) => {
            b.fixtures.repositories[0].authMethod = b.fixtures.repositories[1].authMethod
          },
        },
      )
    })

    it('build page: switching between two running builds shows the log of the selected one', async () => {
      await scenario('switch running builds', '/apps/app-static/builds/build-running', async (ctx) => {
        await waitForText(ctx, 'streamed build line 1 of build-running')
        go(ctx, '/apps/app-static/builds/build-running-2')
        await waitForText(ctx, 'streamed build line 1 of build-running-2')
        expect(ctx.screen.textContent).not.toMatch(/of build-running(?!-2)/)
        expect(ctx.backend.requestsTo('getBuildLogStream').map((r) => r.buildId)).toEqual([
          'build-running',
          'build-running-2',
        ])
      })
    })

    it('build page: Rebuild does not navigate back once the user has left', async () => {
      await scenario('rebuild then leave', '/apps/app-static/builds/build-running', async (ctx) => {
        await waitForText(ctx, 'streamed build line 1')
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout'] })
        try {
          click(ctx, button(ctx, 'Rebuild'))
          await settle(ctx, () => expect(ctx.backend.requestsTo('retryCommitBuild')).toHaveLength(1))
          await vi.advanceTimersByTimeAsync(0)
          click(ctx, link(ctx, '/apps'))
          await settle(ctx, () => expect(window.location.pathname).toBe('/apps'))
          await vi.advanceTimersByTimeAsync(2000)
          ctx.flush()
        } finally {
          vi.useRealTimers()
        }
        await idle(ctx)
        expect(window.location.pathname).toBe('/apps')
      })
    })
  })

  describe('list rows survive a refetch', () => {
    // Each refetch returns new objects; rows keyed by object identity would be recreated and lose their state.
    it('build history: refreshing the list keeps the focused build link', async () => {
      await scenario('builds refetch focus', '/apps/app-runtime/builds', async (ctx) => {
        await settle(ctx, () => link(ctx, '/apps/app-runtime/builds/build-ok'))
        await idle(ctx)
        const focused = link(ctx, '/apps/app-runtime/builds/build-ok')
        focused.focus()
        const before = ctx.backend.requestsTo('getBuilds').length
        const { revalidateBuilds } = await import('/@/libs/api')
        revalidateBuilds('app-runtime')
        await settle(ctx, () => expect(ctx.backend.requestsTo('getBuilds').length).toBeGreaterThan(before))
        await idle(ctx, 100)
        expect(focused.isConnected).toBe(true)
        expect(document.activeElement).toBe(focused)
      })
    })

    it('settings: refreshing the SSH keys keeps an open delete confirmation', async () => {
      await scenario('ssh keys refetch dialog', '/settings', async (ctx) => {
        await waitForText(ctx, 'laptop')
        click(ctx, button(ctx, 'Delete'))
        await waitForText(ctx, 'Delete SSH Key')
        // the kept row still shows the refetched data
        ctx.backend.fixtures.userKeys[0].name = 'renamed-laptop'
        const { revalidateUserKeys } = await import('/@/libs/api')
        revalidateUserKeys()
        await waitForText(ctx, 'renamed-laptop')
        expect(ctx.screen.textContent).toContain('Delete SSH Key')
      })
    })

    it('owners: retrying the session data keeps an open owner delete confirmation', async () => {
      await scenario('owners refetch dialog', '/apps/app-runtime/settings/owners', async (ctx) => {
        await waitForText(ctx, 'Add Owners')
        click(ctx, await settle(ctx, () => button(ctx, 'Delete')).then(() => button(ctx, 'Delete')))
        await waitForText(ctx, 'Delete Owner')
        const before = ctx.backend.requestsTo('getUsers').length
        const { retryAll } = await import('/@/libs/session')
        await retryAll()
        await settle(ctx, () => expect(ctx.backend.requestsTo('getUsers').length).toBeGreaterThan(before))
        await idle(ctx, 100)
        expect(ctx.screen.textContent).toContain('Delete Owner')
      })
    })
  })

  it('build page: a build whose live log is lost shows that, without retrying the stream', async () => {
    await scenario(
      'lost build log',
      '/apps/app-static/builds/build-running',
      async (ctx) => {
        await waitForText(ctx, 'ビルドログを表示できません')
        vi.useFakeTimers({ toFake: ['setTimeout', 'clearTimeout', 'setInterval', 'clearInterval'] })
        try {
          await vi.advanceTimersByTimeAsync(10_000)
          ctx.flush()
        } finally {
          vi.useRealTimers()
        }
        expect(ctx.backend.requestsTo('getBuildLogStream')).toHaveLength(1)
      },
      {
        setup: (b) =>
          b.failMethod('getBuildLogStream', 'build log stream no longer available', 1, Code.FailedPrecondition),
      },
    )
  })

  it('build page: revalidating a finished build neither re-fetches its log nor scrolls it', async () => {
    await scenario('finished build revalidation', '/apps/app-runtime/builds/build-ok', async (ctx) => {
      await waitForText(ctx, 'step 2: done')
      await idle(ctx)
      const log = [...ctx.screen.querySelectorAll<HTMLElement>('code')].find((el) =>
        el.textContent?.includes('step 2: done'),
      ) as HTMLElement
      const scrolls = vi.fn()
      Object.defineProperty(log, 'scrollTop', { configurable: true, get: () => 0, set: scrolls })

      const { revalidateBuild, revalidateApplication } = await import('/@/libs/api')
      revalidateBuild('build-ok')
      revalidateApplication('app-runtime')
      await settle(ctx, () => expect(ctx.backend.requestsTo('getBuild').length).toBeGreaterThanOrEqual(2))
      await idle(ctx, 100)
      expect(ctx.backend.requestsTo('getBuildLog')).toHaveLength(1)
      expect(scrolls).not.toHaveBeenCalled()
    })
  })

  it('app page: an unchanged app revalidation does not refetch the metrics', async () => {
    await scenario('metrics on app revalidation', '/apps/app-runtime', async (ctx) => {
      await settle(ctx, () => expect(ctx.backend.requestsTo('getApplicationMetrics').length).toBeGreaterThan(0))
      await idle(ctx, 100)
      const metrics = ctx.backend.requestsTo('getApplicationMetrics').length
      const apps = ctx.backend.requestsTo('getApplication').length
      const { revalidateApplication } = await import('/@/libs/api')
      revalidateApplication('app-runtime')
      await settle(ctx, () => expect(ctx.backend.requestsTo('getApplication').length).toBeGreaterThan(apps))
      await idle(ctx, 100)
      expect(ctx.backend.requestsTo('getApplicationMetrics')).toHaveLength(metrics)
    })
  })

  describe('settings forms keep unsaved input across revalidation', () => {
    it('app general: a name typed after saving survives the follow-up refetches', async () => {
      await scenario('app rename twice', '/apps/app-runtime/settings', async (ctx) => {
        await settle(ctx, () => field(ctx, 'Application Name'))
        await idle(ctx)
        type(ctx, field(ctx, 'Application Name'), 'first-name')
        await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
        click(ctx, button(ctx, 'Save'))
        await settle(ctx, () => expect(ctx.backend.requestsTo('updateApplication')).toHaveLength(1))
        await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(true))

        type(ctx, field(ctx, 'Application Name'), 'second-name')
        // the save schedules a second refetch 1s later
        await idle(ctx, 1200)
        expect(field(ctx, 'Application Name').value).toBe('second-name')
        expect(button(ctx, 'Save').disabled).toBe(false)
      })
    })

    it('app urls: a newly added row survives an app revalidation', async () => {
      await scenario('add website then revalidate', '/apps/app-runtime/settings/urls', async (ctx) => {
        await waitForText(ctx, '8080')
        await idle(ctx)
        const rows = () => ctx.screen.querySelectorAll(`input[name$='"subdomain"]']`).length
        const before = rows()
        click(ctx, button(ctx, 'Add More'))
        await settle(ctx, () => expect(rows()).toBe(before + 1))

        const { revalidateApplication } = await import('/@/libs/api')
        await revalidateApplication('app-runtime')
        await idle(ctx, 200)
        expect(rows()).toBe(before + 1)
      })
    })

    it('app env vars: a draft survives retryAll', async () => {
      await scenario('env var draft', '/apps/app-runtime/settings/envVars', async (ctx) => {
        await waitForText(ctx, 'FOO', 'bar')
        await idle(ctx)
        const value = () => ctx.screen.querySelector<HTMLInputElement>(`input[name='["variables",0,"value"]']`)
        await settle(ctx, () => expect(value()?.value).toBe('bar'))
        type(ctx, value() as HTMLInputElement, 'draft')

        const { retryAll } = await import('/@/libs/session')
        await retryAll()
        await idle(ctx, 200)
        expect(value()?.value).toBe('draft')
      })
    })

    it('repo general: a name draft survives a repository revalidation', async () => {
      await scenario('repo name draft', '/repos/repo-github/settings', async (ctx) => {
        await settle(ctx, () => field(ctx, 'Repository Name'))
        await idle(ctx)
        type(ctx, field(ctx, 'Repository Name'), 'draft-repo')

        const { revalidateRepository } = await import('/@/libs/api')
        await revalidateRepository('repo-github')
        await idle(ctx, 200)
        expect(field(ctx, 'Repository Name').value).toBe('draft-repo')
      })
    })
  })

  describe('settings panels send only their own fields', () => {
    it('app general: saving a rename does not restore a website removed on the server', async () => {
      await scenario('rename keeps websites', '/apps/app-runtime/settings', async (ctx) => {
        await settle(ctx, () => field(ctx, 'Application Name'))
        await idle(ctx)
        // removed elsewhere while this panel is open
        const app = ctx.backend.fixtures.applications.find((a) => a.id === 'app-runtime')
        if (!app) throw new Error('no app-runtime fixture')
        app.websites = []

        type(ctx, field(ctx, 'Application Name'), 'renamed-app')
        await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
        click(ctx, button(ctx, 'Save'))
        await settle(ctx, () => expect(ctx.backend.requestsTo('updateApplication')).toHaveLength(1))
        const [req] = ctx.backend.requestsTo('updateApplication')
        expect(req).toMatchObject({ id: 'app-runtime', name: 'renamed-app' })
        expect(req.websites).toBeUndefined()
        expect(req.portPublications).toBeUndefined()
        expect(req.config).toBeUndefined()
        expect(req.ownerIds).toBeUndefined()
        expect(app.websites).toEqual([])
      })
    })

    it('repo general: renaming an SSH repository sends only its name', async () => {
      await scenario('rename ssh repo', '/repos/repo-gitea/settings', async (ctx) => {
        await settle(ctx, () => field(ctx, 'Repository Name'))
        await idle(ctx)
        type(ctx, field(ctx, 'Repository Name'), 'renamed-gitea')
        await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
        click(ctx, button(ctx, 'Save'))
        await settle(ctx, () => expect(ctx.backend.requestsTo('updateRepository')).toHaveLength(1))
        const [req] = ctx.backend.requestsTo('updateRepository')
        expect(req).toMatchObject({ id: 'repo-gitea', name: 'renamed-gitea' })
        expect(req.auth).toBeUndefined()
        expect(req.url).toBeUndefined()
      })
    })

    it('repo general: a BASIC-auth repository can be renamed', async () => {
      await scenario(
        'rename basic repo',
        '/repos/repo-github/settings',
        async (ctx) => {
          await settle(ctx, () => field(ctx, 'Repository Name'))
          await idle(ctx)
          type(ctx, field(ctx, 'Repository Name'), 'renamed-basic')
          await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
          click(ctx, button(ctx, 'Save'))
          // the hidden credential fields are not part of this panel, so they neither block nor join the request
          await settle(ctx, () => expect(ctx.backend.requestsTo('updateRepository')).toHaveLength(1))
          const [req] = ctx.backend.requestsTo('updateRepository')
          expect(req).toMatchObject({ id: 'repo-github', name: 'renamed-basic' })
          expect(req.auth).toBeUndefined()
        },
        {
          setup: (b) => {
            const repo = b.fixtures.repositories.find((r) => r.id === 'repo-github')
            if (repo) repo.authMethod = Repository_AuthMethod.BASIC
          },
        },
      )
    })

    it('repo authorization: changing only the URL keeps the SSH key', async () => {
      await scenario('repo url only', '/repos/repo-gitea/settings/authorization', async (ctx) => {
        await settle(ctx, () => field(ctx, 'Repository URL'))
        await idle(ctx)
        type(ctx, field(ctx, 'Repository URL'), 'git@git.trap.jp:traP/moved.git')
        await settle(ctx, () => expect(button(ctx, 'Save').disabled).toBe(false))
        click(ctx, button(ctx, 'Save'))
        await settle(ctx, () => expect(ctx.backend.requestsTo('updateRepository')).toHaveLength(1))
        const [req] = ctx.backend.requestsTo('updateRepository')
        expect(req).toMatchObject({ id: 'repo-gitea', url: 'git@git.trap.jp:traP/moved.git' })
        expect(req.auth).toBeUndefined()
        expect(req.name).toBeUndefined()
      })
    })
  })

  it('app build settings: the database controls follow the app when moving between apps', async () => {
    await scenario('runtime db across apps', '/apps/app-runtime/settings/build', async (ctx) => {
      // app-runtime uses MariaDB
      await waitForText(ctx, 'MariaDB')
      await idle(ctx)
      // broken-app is a runtime app without a database; navigate client-side so the form is reused
      const a = document.createElement('a')
      a.href = '/apps/app-error/settings/build'
      ctx.screen.append(a)
      click(ctx, a)
      await settle(ctx, () => expect(window.location.pathname).toBe('/apps/app-error/settings/build'))
      await waitForText(ctx, 'broken-app')
      await waitForNoText(ctx, 'MariaDB')
    })
  })

  describe('error boundaries', () => {
    // Settings: the key list is its own section, so its failure must not take down the page, header or nav.
    it('a failing section shows its own error and Retry, leaving the page and header usable', async () => {
      await scenario(
        'section error',
        '/settings',
        async (ctx) => {
          // the failure is shown in place of the section, with the section heading kept
          await waitForText(ctx, 'SSH Public Keys', 'Failed to load', 'keys backend is down')
          // everything around it stays rendered and usable
          expect(ctx.screen.textContent).not.toContain('An error has occurred')
          expect(ctx.screen.textContent).toContain('admin-user')
          expect(link(ctx, '/apps')).toBeTruthy()
          click(ctx, link(ctx, '/apps'))
          await waitForText(ctx, 'runtime-app')
        },
        {
          setup: (b) => b.failMethod('getUserKeys', 'keys backend is down'),
          expectedErrors: ['[section: SSH Public Keys]'],
        },
      )
    })

    it('Retry recovers the section once the backend is fixed', async () => {
      await scenario(
        'section retry',
        '/settings',
        async (ctx) => {
          await waitForText(ctx, 'Failed to load')
          const before = ctx.backend.requestsTo('getUserKeys').length

          // still down: Retry re-asks the backend and the section fails again, in place
          click(ctx, button(ctx, 'Retry'))
          await settle(ctx, () => expect(ctx.backend.requestsTo('getUserKeys').length).toBeGreaterThan(before))
          await waitForText(ctx, 'Failed to load')

          ctx.backend.recover('getUserKeys')
          click(ctx, button(ctx, 'Retry'))
          await waitForText(ctx, 'laptop')
          await waitForNoText(ctx, 'Failed to load')
        },
        {
          setup: (b) => b.failMethod('getUserKeys', 'keys backend is down'),
          expectedErrors: ['[section: SSH Public Keys]'],
        },
      )
    })

    it('app page: a failing Usage section does not take down the other sections or the tabs', async () => {
      await scenario(
        'usage error',
        '/apps/app-runtime',
        async (ctx) => {
          await waitForText(ctx, 'Usage', 'Failed to load', 'metrics are down')
          // siblings and the app navigation are intact
          await waitForText(ctx, 'Branch Resolution', 'feat: add feature A', 'previous log line')
          expect(ctx.screen.textContent).not.toContain('An error has occurred')
          expect(link(ctx, '/apps/app-runtime/builds')).toBeTruthy()

          ctx.backend.recover('getAvailableMetrics')
          click(ctx, button(ctx, 'Retry'))
          await waitForNoText(ctx, 'Failed to load')
        },
        {
          setup: (b) => b.failMethod('getAvailableMetrics', 'metrics are down'),
          expectedErrors: ['[section: Usage]'],
        },
      )
    })

    it('the failure of the header user info stays in the header', async () => {
      await scenario(
        'header error',
        '/settings',
        async (ctx) => {
          await waitForText(ctx, 'Retry')
          // the page itself is fine
          await waitForText(ctx, 'laptop')
          expect(ctx.screen.textContent).not.toContain('An error has occurred')
          ctx.backend.recover('getMe')
          click(ctx, buttonContaining(ctx, 'Retry'))
          await waitForText(ctx, 'admin-user')
          await waitForNoText(ctx, 'Retry')
        },
        { setup: (b) => b.failMethod('getMe', 'me is down'), expectedErrors: ['[section: User Info]'] },
      )
    })

    it('a page whose own data fails shows its error inside the page, then Retry recovers it', async () => {
      await scenario(
        'page error',
        '/repos/repo-github',
        async (ctx) => {
          await waitForText(ctx, 'An error has occurred', 'repo is down')
          // the header (and its nav) stay
          expect(link(ctx, '/apps')).toBeTruthy()
          ctx.backend.recover('getRepository')
          click(ctx, button(ctx, 'Retry'))
          await waitForText(ctx, 'github-repo', 'runtime-app')
          await waitForNoText(ctx, 'An error has occurred')
        },
        {
          expectErrorView: true,
          setup: (b) => b.failMethod('getRepository', 'repo is down'),
          expectedErrors: ['[page]'],
        },
      )
    })
  })
})

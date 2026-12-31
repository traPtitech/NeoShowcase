import { createForm, Field, Form } from '@formisch/solid/v2'
import { type Component, createSignal, For, Show } from 'solid-js'
import * as v from 'valibot'
import { GetApplicationsRequest_Scope, type MCPToken } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { DataTable } from '/@/components/layouts/DataTable'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { List } from '/@/components/templates/List'
import { Button } from '/@/components/UI/Button'
import { TextField } from '/@/components/UI/TextField'
import { client, getMCPTokens, handleAPIError, revalidateMCPTokens } from '/@/libs/api'
import { dateHuman } from '/@/libs/format'
import { createLiveQuery } from '/@/libs/liveQuery'
import { createMutation } from '/@/libs/mutation'
import { keepFresh } from '/@/libs/recovery'
import { toast } from '/@/libs/toast'
import useModal from '/@/libs/useModal'

const schema = v.object({
  name: v.pipe(v.string(), v.trim(), v.nonEmpty('Enter Name'), v.maxLength(100)),
  lifetime: v.pipe(v.string(), v.regex(/^([1-9]|[12][0-9]|30)$/, '1〜30日を指定してください')),
})

const ownedApplications = async () =>
  (await client.getApplications({ scope: GetApplicationsRequest_Scope.MINE })).applications

const appLabel = (app: { name: string; refName: string }) => `${app.name} · ${app.refName}`

const Issue: Component<{ modal: ReturnType<typeof useModal> }> = (props) => {
  const { Modal, close } = props.modal
  const [secret, setSecret] = createSignal('')
  const [ids, setIDs] = createSignal<string[]>([])
  const [builds, setBuilds] = createSignal(false)
  const [control, setControl] = createSignal(false)
  const apps = createLiveQuery(() => true, ownedApplications)
  const form = createForm({ schema, initialInput: { name: '', lifetime: '7' } })
  const submit = async (values: v.InferOutput<typeof schema>) => {
    try {
      const { token } = await client.createMCPToken({
        name: values.name,
        lifetimeDays: Number(values.lifetime),
        applicationIds: ids(),
        readBuilds: builds(),
        controlApplications: control(),
      })
      setSecret(token)
      revalidateMCPTokens()
    } catch (e) {
      handleAPIError(e, 'MCPトークンの発行に失敗しました')
    }
  }
  return (
    <Show
      when={secret()}
      fallback={
        <Form of={form} onSubmit={submit} class="flex min-h-0 flex-col">
          <Modal.Header>Create MCP Token</Modal.Header>
          <Modal.Body>
            <div class="flex flex-col gap-4">
              <Field of={form} path={['name']}>
                {(field) => (
                  <TextField
                    label="Name"
                    required
                    maxlength={100}
                    {...field.props}
                    value={field.input}
                    error={field.errors?.[0]}
                  />
                )}
              </Field>
              <Field of={form} path={['lifetime']}>
                {(field) => (
                  <TextField
                    label="Lifetime (days)"
                    type="number"
                    required
                    min={1}
                    max={30}
                    {...field.props}
                    value={field.input}
                    error={field.errors?.[0]}
                  />
                )}
              </Field>
              <fieldset class="flex flex-col gap-2">
                <legend class="h4-bold mb-2">Applications</legend>
                <p class="text-text-grey">状態の閲覧を許可するアプリを選択してください（最大100件）。</p>
                <For each={apps()} keyed={(a) => a.id} fallback={<p>所有しているアプリはありません。</p>}>
                  {(app) => (
                    <label class="flex items-center gap-2">
                      <input
                        type="checkbox"
                        checked={ids().includes(app().id)}
                        onChange={(e) =>
                          setIDs(e.currentTarget.checked ? [...ids(), app().id] : ids().filter((id) => id !== app().id))
                        }
                      />
                      <span>
                        {appLabel(app())} · {app().id}
                      </span>
                    </label>
                  )}
                </For>
              </fieldset>
              <label class="flex items-center gap-2">
                <input type="checkbox" checked={builds()} onChange={(e) => setBuilds(e.currentTarget.checked)} />
                ビルド履歴の閲覧も許可する
              </label>
              <label class="flex items-center gap-2">
                <input type="checkbox" checked={control()} onChange={(e) => setControl(e.currentTarget.checked)} />
                選択したアプリの起動・再起動・停止を許可する
              </label>
              <Show when={control()}>
                <p class="text-text-grey">
                  起動・再起動時にはリポジトリが更新され、同じリポジトリを使う他のアプリにも新しいコミットがデプロイされることがあります。停止するとサービスが中断します。
                </p>
              </Show>
            </div>
          </Modal.Body>
          <Modal.Footer>
            <Button variants="text" size="medium" type="button" onClick={close}>
              Cancel
            </Button>
            <Button
              variants="primary"
              size="medium"
              type="submit"
              disabled={!form.isValid || ids().length === 0 || ids().length > 100 || form.isSubmitting}
              loading={form.isSubmitting}
            >
              Create Token
            </Button>
          </Modal.Footer>
        </Form>
      }
    >
      <Modal.Header>MCP Token</Modal.Header>
      <Modal.Body>
        <div class="flex flex-col gap-4">
          <p>トークンは再表示できません。コピーして安全に保管してください。</p>
          <TextField label="Server URL" readOnly copyable value={new URL('/mcp', window.location.origin).href} />
          <TextField label="Bearer Token" readOnly copyable value={secret()} />
        </div>
      </Modal.Body>
      <Modal.Footer>
        <Button variants="primary" size="medium" onClick={close}>
          Done
        </Button>
      </Modal.Footer>
    </Show>
  )
}

const Row: Component<{ token: MCPToken; appLabels: Map<string, string> }> = (props) => {
  const { Modal, open, close } = useModal()
  const revoke = createMutation(async () => {
    await client.revokeMCPToken({ id: props.token.id })
    close()
    toast.success('MCPトークンを失効させました')
    revalidateMCPTokens()
    await Promise.allSettled([getMCPTokens()])
  }, 'MCPトークンの失効に失敗しました')
  return (
    <>
      <div class="bg-ui-primary flex w-full items-center justify-between gap-2 px-5 py-4">
        <div class="min-w-0">
          <div class="h4-bold truncate">{props.token.name}</div>
          <div class="text-text-grey">
            {props.token.applicationIds.length}件のアプリの状態{props.token.readBuilds ? '・ビルド履歴' : ''}
            {props.token.controlApplications ? '・起動・再起動・停止' : '（読み取り専用）'} ·{' '}
            <Show when={props.token.expiresAt}>{(at) => dateHuman(at())}</Show> まで
          </div>
          <ul>
            <For each={props.token.applicationIds}>
              {(id) => (
                <li>
                  <OptionalBoundary>{props.appLabels.get(id) ?? '利用不可'} · </OptionalBoundary>
                  {id}
                </li>
              )}
            </For>
          </ul>
        </div>
        <Button variants="textError" size="medium" onClick={open}>
          Revoke
        </Button>
      </div>
      <Modal.Container>
        <Modal.Header>Revoke MCP Token</Modal.Header>
        <Modal.Body>「{props.token.name}」を使ったアクセスを停止します。</Modal.Body>
        <Modal.Footer>
          <Button variants="text" size="medium" onClick={close}>
            Cancel
          </Button>
          <Button variants="primaryError" size="medium" onClick={revoke.run} loading={revoke.pending()}>
            Yes, Revoke
          </Button>
        </Modal.Footer>
      </Modal.Container>
    </>
  )
}

export const Tokens = () => {
  const modal = useModal()
  const tokens = createLiveQuery(
    () => true,
    () => getMCPTokens(),
  )
  const appLabels = createLiveQuery(
    () =>
      tokens()
        .map((token) => token.id)
        .join(','),
    async () => new Map((await ownedApplications()).map((app) => [app.id, appLabel(app)])),
  )
  keepFresh(revalidateMCPTokens)
  return (
    <DataTable.Container>
      <div class="flex w-full flex-wrap items-end justify-between gap-2">
        <DataTable.Titles>
          <DataTable.Title>MCP Tokens</DataTable.Title>
          <DataTable.SubTitle>MCPクライアントに許可するアプリと操作を選択します。</DataTable.SubTitle>
        </DataTable.Titles>
        <Button variants="primary" size="medium" onClick={modal.open}>
          New MCP Token
        </Button>
      </div>
      <List.Container>
        <For each={tokens()} keyed={(t) => t.id} fallback={<div class="text-text-grey px-5 py-4">No MCP Tokens</div>}>
          {(token) => <Row token={token()} appLabels={appLabels()} />}
        </For>
      </List.Container>
      <modal.Modal.Container>
        <Show when={modal.isOpen()}>
          <Issue modal={modal} />
        </Show>
      </modal.Modal.Container>
    </DataTable.Container>
  )
}

import { Field, getInput, setErrors, setInput } from '@formisch/solid/v2'
import { type Component, createEffect, createMemo, Loading, Show } from 'solid-js'
import type { Repository } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { ComboBox } from '/@/components/templates/Select'
import { getRepositoryRefs } from '/@/libs/api'
import { toast } from '/@/libs/toast'
import type { ApplicationFormStore } from '../../../schema/applicationSchema'

type Props = {
  form: ApplicationFormStore
  repo: Repository
  hasPermission?: boolean
}

const refNamePath = ['form', 'refName'] as const

/** ブランチ一覧の取得を待つので、`<Loading>` の中に置く */
const BranchCheck: Component<{ form: ApplicationFormStore; branches: string[] }> = (props) => {
  // 設定されていたブランチが見つからなかった場合 (ブランチが削除された場合等) は、エラーを表示して入力を空にする。
  // - 存在チェックには非同期に取得するブランチ一覧が要るので、スキーマ (静的な validator) には書けない
  // - 空文字列はスキーマの nonEmpty が弾くので、別のブランチを選ぶまで送信できない
  //   (undefined にすると更新スキーマでは v.optional = "更新しないプロパティ" として通ってしまう)
  createEffect(
    () => ({ refName: getInput(props.form, { path: refNamePath }), branches: props.branches }),
    ({ refName, branches }) => {
      // 未入力 (スキーマの nonEmpty に任せる)、または候補が無い場合は何もしない
      if (!refName || branches.length === 0) return
      if (branches.includes(refName)) {
        setErrors(props.form, { path: refNamePath, errors: null })
      } else {
        setErrors(props.form, {
          path: refNamePath,
          errors: [`設定されたブランチ(${refName})は存在しないブランチ名です`],
        })
        setInput(props.form, { path: refNamePath, input: '' })
      }
    },
  )

  return null
}

const BranchField: Component<Props> = (props) => {
  // 裏で再取得されることもあるので、知らせるのは1回だけにする
  let reported = false
  // ブランチ取得の失敗時は502エラーが返ってくるため、候補なしとして扱う (このメモは取得ごとに1回だけ評価される)
  const branches = createMemo(() =>
    getRepositoryRefs(props.repo.id).then(
      (refs): string[] => refs.map((r) => r.refName).filter((b) => !b.startsWith('refs/')),
      (e): string[] => {
        console.trace(e)
        if (!reported) toast.error('ブランチの取得に失敗しました。リポジトリへのアクセス権を確認してください。')
        reported = true
        return []
      },
    ),
  )

  return (
    <Loading
      fallback={
        <ComboBox
          label="Branch"
          required
          placeholder={getInput(props.form, { path: refNamePath }) || 'Select Branch'}
          options={[]}
          value={undefined}
          disabled
        />
      }
    >
      <BranchCheck form={props.form} branches={branches()} />
      {/* Kobalte reads `options` untracked at construction, so mount the combobox only once the branches are known */}
      <Show when={branches()}>
        {(options) => (
          <Field of={props.form} path={refNamePath}>
            {(field) => (
              <ComboBox
                label="Branch"
                required
                info={{
                  content: (
                    <>
                      <div>Gitブランチ名またはRef</div>
                      <div>入力するか、右端のボタンを押すと候補を表示</div>
                    </>
                  ),
                }}
                {...field.props}
                placeholder="Select Branch"
                options={options().map((branch) => ({ label: branch, value: branch }))}
                disabled={options().length === 0}
                value={field.input}
                setValue={(v) => field.onInput(v)}
                error={field.errors?.[0]}
                readOnly={!(props.hasPermission ?? true)}
              />
            )}
          </Field>
        )}
      </Show>
    </Loading>
  )
}

export default BranchField

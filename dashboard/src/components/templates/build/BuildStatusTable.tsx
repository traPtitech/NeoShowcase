import { type Timestamp, timestampDate } from '@bufbuild/protobuf/wkt'
import { useNavigate } from '@solidjs/router'
import { type Component, createEffect, createMemo, For, onSettled, Show } from 'solid-js'
import {
  type Application,
  type Build,
  BuildStatus,
  type Repository,
  type SimpleCommit,
} from '/@/api/neoshowcase/protobuf/gateway_pb'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { CommitLinesSkeleton } from '/@/components/templates/Skeletons'
import { Button } from '/@/components/UI/Button'
import { ToolTip } from '/@/components/UI/ToolTip'
import { client } from '/@/libs/api'
import { buildStatusStr } from '/@/libs/application'
import { diffHuman, durationHuman, shortSha } from '/@/libs/format'
import { createMutation } from '/@/libs/mutation'
import { sleep } from '/@/libs/sleep'
import { toast } from '/@/libs/toast'
import { List } from '../List'
import { BuildStatusIcon } from './BuildStatusIcon'

const BuildStatusTable: Component<{
  app: Application
  repo: Repository
  build: Build
  commit: SimpleCommit | undefined
  refetch: () => Promise<void>
  hasPermission: boolean
}> = (props) => {
  const navigate = useNavigate()

  // 再ビルド後の遷移は、このビルドを表示している間だけ行う (離れた後や別のビルドに移った後に引き戻さない)
  const buildID = createMemo(() => props.build.id)
  let visit = 0
  const leave = () => {
    visit++
  }
  createEffect(buildID, leave, { defer: true })
  onSettled(() => leave)

  const rebuild = createMutation(
    async () => {
      const applicationId = props.app.id
      const startedIn = visit
      await client.retryCommitBuild({ applicationId, commit: props.build.commit })
      toast.success('再ビルドを開始しました')
      // 非同期でビルドが開始されるので1秒程度待ってから遷移
      await sleep(1000)
      if (visit !== startedIn) return
      void props.refetch()
      navigate(`/apps/${applicationId}`)
    },
    '再ビルドに失敗しました',
    buildID,
  )

  const cancelBuild = createMutation(
    async () => {
      await client.cancelBuild({ buildId: props.build.id })
      toast.success('ビルドをキャンセルしました')
      await props.refetch()
    },
    'ビルドのキャンセルに失敗しました',
    buildID,
  )

  const commitDisplay = () => {
    const c = props.commit
    if (!c?.commitDate) {
      return shortSha(props.build.commit)
    }

    const diff = diffHuman(timestampDate(c.commitDate))
    const localeString = timestampDate(c.commitDate).toLocaleString()
    return (
      <div class="flex flex-col">
        <For each={c.message.split('\n')}>{(line) => <div>{line}</div>}</For>
        <div class="caption-regular text-text-grey">
          {c.authorName}
          <span>, </span>
          <ToolTip content={localeString}>
            <span>{diff()}</span>
          </ToolTip>
          <span>, </span>
          {shortSha(c.hash)}
        </div>
      </div>
    )
  }

  return (
    <List.Container>
      <div class="bg-ui-secondary flex w-full items-center gap-2 px-5 py-4">
        <div class="text text-medium flex w-full items-center gap-1 text-black">
          <BuildStatusIcon state={props.build.status} size={24} />
          {buildStatusStr[props.build.status]}
        </div>
        <OptionalBoundary>
          <Show when={!props.build.retriable && props.hasPermission}>
            <Button
              variants="borderError"
              size="small"
              onClick={rebuild.run}
              loading={rebuild.pending()}
              tooltip={{ content: '同じコミットで再ビルド' }}
            >
              Rebuild
            </Button>
          </Show>
          <Show
            when={
              (props.build.status === BuildStatus.QUEUED || props.build.status === BuildStatus.BUILDING) &&
              props.hasPermission
            }
          >
            <Button variants="borderError" size="small" onClick={cancelBuild.run} loading={cancelBuild.pending()}>
              Cancel Build
            </Button>
          </Show>
        </OptionalBoundary>
      </div>
      <List.Row>
        <List.RowContent>
          <List.RowTitle>Source Commit</List.RowTitle>
          <List.RowData>
            <OptionalBoundary fallback={shortSha(props.build.commit)} skeleton={<CommitLinesSkeleton />}>
              {commitDisplay()}
            </OptionalBoundary>
          </List.RowData>
        </List.RowContent>
      </List.Row>
      <List.Columns>
        <Show when={props.build.queuedAt} keyed>
          {(queuedAt) => {
            const date = timestampDate(queuedAt)
            const diff = diffHuman(date)
            const localeString = date.toLocaleString()
            return (
              <List.Row>
                <List.RowContent>
                  <List.RowTitle>キュー登録時刻</List.RowTitle>
                  <ToolTip content={localeString}>
                    <List.RowData>{diff()}</List.RowData>
                  </ToolTip>
                </List.RowContent>
              </List.Row>
            )
          }}
        </Show>
        <Show when={props.build.startedAt?.valid && props.build.startedAt} fallback={'-'} keyed>
          {(startedAt) => {
            const ts = timestampDate(startedAt.timestamp as Timestamp)
            const diff = diffHuman(ts)
            const localeString = ts.toLocaleString()
            return (
              <List.Row>
                <List.RowContent>
                  <List.RowTitle>ビルド開始時刻</List.RowTitle>
                  <ToolTip content={localeString}>
                    <List.RowData>{diff()}</List.RowData>
                  </ToolTip>
                </List.RowContent>
              </List.Row>
            )
          }}
        </Show>
      </List.Columns>
      <List.Columns>
        <List.Row>
          <List.RowContent>
            <List.RowTitle>ビルド終了時刻</List.RowTitle>
            <Show when={props.build.finishedAt?.valid && props.build.finishedAt} fallback={'-'} keyed>
              {(finishedAt) => {
                const ts = timestampDate(finishedAt.timestamp as Timestamp)
                const diff = diffHuman(ts)
                const localeString = ts.toLocaleString()
                return (
                  <ToolTip content={localeString}>
                    <List.RowData>{diff()}</List.RowData>
                  </ToolTip>
                )
              }}
            </Show>
          </List.RowContent>
        </List.Row>
        <List.Row>
          <List.RowContent>
            <List.RowTitle>ビルド時間</List.RowTitle>
            <Show when={props.build.finishedAt?.valid && props.build.startedAt?.valid} fallback={'-'}>
              <List.RowData>
                {durationHuman(
                  timestampDate(props.build.finishedAt!.timestamp!).getTime() -
                    timestampDate(props.build.startedAt!.timestamp!).getTime(),
                )}
              </List.RowData>
            </Show>
          </List.RowContent>
        </List.Row>
      </List.Columns>
    </List.Container>
  )
}

export default BuildStatusTable

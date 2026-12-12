import { timestampDate } from '@bufbuild/protobuf/wkt'
import { type Component, For, Show } from 'solid-js'
import type { Application } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { AppStatusIcon } from '/@/components/templates/app/AppStatusIcon'
import { List } from '/@/components/templates/List'
import { CommitLinesSkeleton } from '/@/components/templates/Skeletons'
import { Button } from '/@/components/UI/Button'
import JumpButton from '/@/components/UI/JumpButton'
import { ToolTip } from '/@/components/UI/ToolTip'
import { useApplicationData } from '/@/features/application/data'
import { ApplicationState, errorCommit } from '/@/libs/application'
import { diffHuman, shortSha } from '/@/libs/format'

const AppBranchResolution: Component<{
  app: Application
  refreshCommit: () => void
  refreshing: boolean
  hasPermission: boolean
}> = (props) => {
  const { commits } = useApplicationData()
  const commit = () => commits()[props.app.commit]
  const isErrorCommit = () => props.app.commit === errorCommit
  const branch = () => (
    <div class="flex w-full items-center gap-1">
      <div class="i-mdi:source-branch shrink-0 text-xl/5" />
      <div class="overflow-wrap-anywhere flex min-w-0 flex-wrap items-center gap-1">
        {`${props.app.refName} → `}
        <Show when={isErrorCommit()} fallback={shortSha(props.app.commit)}>
          <AppStatusIcon state={ApplicationState.Error} size={20} />
          Error
        </Show>
      </div>
    </div>
  )
  const commitDetail = () => {
    const c = commit()
    if (!c?.commitDate) return

    const diff = diffHuman(timestampDate(c.commitDate))
    const localeString = timestampDate(c.commitDate).toLocaleString()
    return (
      <div class="w-full">
        <For each={c.message.split('\n')}>{(line) => <div class="truncate">{line}</div>}</For>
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
      <List.Row class="max-md:flex-wrap max-md:justify-end">
        <List.RowContent class="gap-1">
          {branch()}
          <OptionalBoundary skeleton={<CommitLinesSkeleton />}>{commitDetail()}</OptionalBoundary>
        </List.RowContent>
        <OptionalBoundary>
          <Show when={props.hasPermission}>
            <Button
              variants="ghost"
              size="medium"
              onClick={props.refreshCommit}
              loading={props.refreshing}
              tooltip={{
                content: (
                  <>
                    <div>リポジトリの最新コミットを取得</div>
                    <div>Pro Tip: Webhookを設定することで</div>
                    <div>同期して更新されます</div>
                  </>
                ),
              }}
            >
              Refresh Commit
            </Button>
          </Show>
        </OptionalBoundary>
        <JumpButton href={`/apps/${props.app.id}/settings`} tooltip="設定を変更" />
      </List.Row>
    </List.Container>
  )
}

export default AppBranchResolution

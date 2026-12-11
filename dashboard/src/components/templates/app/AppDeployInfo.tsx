import { timestampDate } from '@bufbuild/protobuf/wkt'
import { type Component, For, Show } from 'solid-js'
import { type Application, type Build, DeployType } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { styled } from '/@/components/styled-components'
import Badge from '/@/components/UI/Badge'
import { BoneText } from '/@/components/UI/Bone'
import { Button } from '/@/components/UI/Button'
import Code from '/@/components/UI/Code'
import JumpButton from '/@/components/UI/JumpButton'
import { ToolTip } from '/@/components/UI/ToolTip'
import { URLText } from '/@/components/UI/URLText'
import { useApplicationData } from '/@/features/application/data'
import { ApplicationState, deploymentState, getWebsiteURL } from '/@/libs/application'
import { titleCase } from '/@/libs/casing'
import { diffHuman, shortSha } from '/@/libs/format'
import { systemInfo } from '/@/libs/session'
import { List } from '../List'
import { AppStatusIcon } from './AppStatusIcon'

const DeployInfoContainer = styled('div', 'flex w-full items-center gap-2 bg-ui-primary px-5 py-4')

const AppDeployInfo: Component<{
  app: Application
  startApp: () => void
  stopApp: () => void
  /** Starting or stopping the app is in progress. */
  busy: boolean
  deployedBuild: Build | undefined
  latestBuildId: string | undefined
  hasPermission: boolean
}> = (props) => {
  const { commits } = useApplicationData()

  const deployedCommit = () => commits()[props.deployedBuild?.commit || '']
  const deployedHash = () => {
    const hash = props.deployedBuild?.commit
    return hash ? `Build at ${shortSha(hash)}` : '<no build>'
  }
  const deployedCommitDisplay = () => {
    const c = deployedCommit()
    if (!c?.commitDate) return deployedHash()

    const firstLine = c.message.split('\n')[0]
    const diff = diffHuman(timestampDate(c.commitDate))
    const tooltip = (
      <div class="flex flex-col">
        <For each={c.message.split('\n')}>{(line) => <div>{line}</div>}</For>
        <div>
          {c.authorName}, {diff()}, {shortSha(c.hash)}
        </div>
      </div>
    )
    return (
      <ToolTip content={tooltip} class="min-w-0">
        <div class="truncate">{firstLine}</div>
      </ToolTip>
    )
  }

  const sshAccessCommand = () => `ssh -p ${systemInfo().ssh?.port} ${props.app.id}@${systemInfo().ssh?.host}`

  return (
    <div class="border-ui-border bg-ui-border grid w-full grid-cols-[minmax(0,1fr)_minmax(0,2fr)] gap-0.25 overflow-hidden rounded-lg border max-md:grid-cols-1">
      <div
        class={[
          'motion-tint h3-medium text-text-black relative grid w-full cursor-pointer grid-rows-[1fr_2fr_1fr] justify-center',
          deploymentState(props.app) === ApplicationState.Running &&
            'bg-color-overlay-ui-primary-to-transparency-success-selected hover:bg-color-overlay-ui-primary-to-transparency-success-hover',
          deploymentState(props.app) === ApplicationState.Serving &&
            'bg-color-overlay-ui-primary-to-transparency-primary-selected hover:bg-color-overlay-ui-primary-to-transparency-primary-hover',
          deploymentState(props.app) === ApplicationState.Idle &&
            'bg-color-overlay-ui-primary-to-black-alpha-200 hover:bg-color-overlay-ui-primary-to-black-alpha-100',
          deploymentState(props.app) === ApplicationState.Sleeping &&
            'bg-color-overlay-ui-primary-to-violet-200 hover:bg-color-overlay-ui-primary-to-violet-100',
          deploymentState(props.app) === ApplicationState.Deploying &&
            'bg-color-overlay-ui-primary-to-transparency-warn-selected hover:bg-color-overlay-ui-primary-to-transparency-warn-hover',
          deploymentState(props.app) === ApplicationState.Error &&
            'bg-color-overlay-ui-primary-to-transparency-error-selected hover:bg-color-overlay-ui-primary-to-transparency-error-hover',
        ]}
      >
        <div />
        <div class="flex flex-col items-center justify-center gap-2">
          <AppStatusIcon state={deploymentState(props.app)} size={80} />
          {deploymentState(props.app)}
        </div>
        <OptionalBoundary skeleton={<div class="h-8" />}>
          <Show when={props.hasPermission}>
            <div class="flex items-center gap-2">
              <Button variants="primary" size="small" onClick={props.startApp} loading={props.busy}>
                {props.app.running ? 'Restart App' : 'Start App'}
              </Button>
              <Button
                variants="primary"
                size="small"
                onClick={props.stopApp}
                disabled={!props.app.running}
                loading={props.busy}
              >
                Stop App
              </Button>
            </div>
          </Show>
        </OptionalBoundary>
      </div>
      <div class="grid h-full w-full grid-cols-2 gap-0.25">
        <DeployInfoContainer class={props.app.containerMessage === '' ? 'col-span-2' : 'max-md:col-span-2'}>
          <List.RowContent>
            <List.RowTitle>Deploy Type</List.RowTitle>
            <List.RowData>{titleCase(DeployType[props.app.deployType])}</List.RowData>
          </List.RowContent>
          <JumpButton href={`/apps/${props.app.id}/settings/build`} tooltip="設定を変更" />
        </DeployInfoContainer>
        <Show when={props.app.containerMessage !== ''}>
          <DeployInfoContainer class="max-md:col-span-2">
            <List.RowContent>
              <List.RowTitle>Container Status</List.RowTitle>
              <List.RowData>{props.app.containerMessage}</List.RowData>
            </List.RowContent>
          </DeployInfoContainer>
        </Show>
        <DeployInfoContainer class={'col-span-2'}>
          <List.RowContent>
            <List.RowTitle>Source Commit</List.RowTitle>
            <List.RowData>
              <OptionalBoundary skeleton={<BoneText class="w-40" />}>
                <OptionalBoundary fallback={deployedHash()}>{deployedCommitDisplay()}</OptionalBoundary>
                <Show when={props.deployedBuild?.id === props.latestBuildId}>
                  <ToolTip content="最新のビルドがデプロイされています" class="shrink-0">
                    <Badge variant="success">Latest</Badge>
                  </ToolTip>
                </Show>
              </OptionalBoundary>
            </List.RowData>
          </List.RowContent>
          <OptionalBoundary>
            <Show when={props.deployedBuild}>
              <JumpButton href={`/apps/${props.app.id}/builds/${props.deployedBuild?.id}`} tooltip="ビルドの詳細" />
            </Show>
          </OptionalBoundary>
        </DeployInfoContainer>
        <DeployInfoContainer class={'col-span-2'}>
          <List.RowContent>
            <List.RowTitle>
              URLs
              <Badge variant="text">{props.app.websites.length}</Badge>
            </List.RowTitle>
            <For each={props.app.websites.map(getWebsiteURL)}>
              {(url) => (
                <List.RowData>
                  <URLText text={url} href={url} />
                </List.RowData>
              )}
            </For>
          </List.RowContent>
          <JumpButton href={`/apps/${props.app.id}/settings/urls`} tooltip="設定を変更" />
        </DeployInfoContainer>
        <Show when={props.app.deployType === DeployType.RUNTIME}>
          <DeployInfoContainer class={'col-span-2'}>
            <List.RowContent>
              <List.RowTitle>SSH Access</List.RowTitle>
              <Code value={sshAccessCommand()} copyable />
              <Show when={deploymentState(props.app) !== ApplicationState.Running}>
                <List.RowData>現在アプリが起動していないためSSHアクセスはできません</List.RowData>
              </Show>
              <Show when={deploymentState(props.app) === ApplicationState.Sleeping}>
                <List.RowData>アプリのURLにアクセスがあった場合、自動的に起動します</List.RowData>
              </Show>
            </List.RowContent>
          </DeployInfoContainer>
        </Show>
      </div>
    </div>
  )
}

export default AppDeployInfo

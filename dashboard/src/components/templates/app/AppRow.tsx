import { timestampDate } from '@bufbuild/protobuf/wkt'
import { type Component, For, Show } from 'solid-js'
import type { Application } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { styled } from '/@/components/styled-components'
import Badge from '/@/components/UI/Badge'
import { ToolTip } from '/@/components/UI/ToolTip'
import type { CommitsMap } from '/@/libs/api'
import { applicationState, getWebsiteURL } from '/@/libs/application'
import { diffHuman, shortSha } from '/@/libs/format'
import { AppStatusIcon } from './AppStatusIcon'

const Container = styled(
  'div',
  'motion-tint w-full cursor-pointer bg-ui-primary p-4 pl-5 hover:bg-color-overlay-ui-primary-to-black-alpha-50',
)
const darkContainerStyle = 'bg-ui-secondary hover:bg-color-overlay-ui-secondary-to-black-alpha-50'

const TitleContainer = styled('div', 'flex w-full items-center gap-2')

const AppName = styled('div', 'h4-regular grow truncate text-text-black')

const UpdatedAt = styled('div', 'caption-regular whitespace-nowrap text-text-grey')

const MetaContainer = styled('div', 'caption-regular flex w-full items-center gap-1 p-0 pl-8 text-text-grey')

export interface Props {
  app: Application
  dark?: boolean
  commits?: CommitsMap
}

export const AppRow: Component<Props> = (props) => {
  const commit = () => props.commits?.[props.app.commit || '']
  const commitLine = () => commit()?.message.split('\n')[0]
  const commitDisplay = () => {
    const message = commitLine()
    return message ? `${props.app.refName} | ${message}` : props.app.refName
  }
  const commitTooltip = () => {
    const c = commit()
    if (!c?.commitDate) return `${shortSha(props.app.commit)}`
    const diff = diffHuman(timestampDate(c.commitDate))
    return (
      <>
        <For each={c.message.split('\n')}>{(line) => <div>{line}</div>}</For>
        <div>
          {c.authorName}, {diff()}, {shortSha(c.hash)}
        </div>
      </>
    )
  }

  return (
    <a href={`/apps/${props.app.id}`}>
      <Container class={props.dark && darkContainerStyle}>
        <TitleContainer>
          <AppStatusIcon state={applicationState(props.app)} />
          <AppName>{props.app.name}</AppName>
          <Show when={props.app.updatedAt} keyed>
            {(updatedAt) => {
              const date = timestampDate(updatedAt)
              const diff = diffHuman(date)
              return (
                <ToolTip content={date.toLocaleString()} class="shrink-0">
                  <UpdatedAt>{diff()}</UpdatedAt>
                </ToolTip>
              )
            }}
          </Show>
        </TitleContainer>
        <MetaContainer>
          <div class="i-mdi:source-branch shrink-0 text-base" />
          <OptionalBoundary fallback={<div class="truncate">{props.app.refName}</div>}>
            <ToolTip content={commitTooltip()} style="left" class="min-w-0">
              <div class="truncate">{commitDisplay()}</div>
            </ToolTip>
          </OptionalBoundary>
          <Show when={props.app.websites.length > 0}>
            <div class="ml-auto max-w-1/2 shrink-0 truncate text-right">{getWebsiteURL(props.app.websites[0])}</div>
            <Show when={props.app.websites.length > 1}>
              <Badge variant="text">{`+${props.app.websites.length - 1}`}</Badge>
            </Show>
          </Show>
        </MetaContainer>
      </Container>
    </a>
  )
}

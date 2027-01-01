import { type Component, Show } from 'solid-js'
import type { Repository } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { styled } from '/@/components/styled-components'
import { Button } from '/@/components/UI/Button'
import { isOwner } from '/@/libs/api'
import { originToIcon, repositoryURLToOrigin } from '/@/libs/application'
import { me } from '/@/libs/session'

const Container = styled('div', 'flex h-19 w-full items-center gap-8 bg-ui-primary p-4 pl-5 max-md:gap-3')

const TitleContainer = styled('div', 'flex w-full items-center gap-2 overflow-hidden')

export interface Props {
  repository: Repository
  appCount?: number
}

export const RepositoryRow: Component<Props> = (props) => {
  const canEdit = () => isOwner(me(), props.repository)

  return (
    <Container>
      <TitleContainer>
        {originToIcon(repositoryURLToOrigin(props.repository.url), 24)}
        <div class="flex min-w-0 items-center gap-2 max-md:flex-col max-md:items-start max-md:gap-0">
          <a href={`/repos/${props.repository.id}`} class="max-w-full min-w-0">
            <div class="h4-bold text-text-black truncate">{props.repository.name}</div>
          </a>
          <div class="caption-regular text-text-grey whitespace-nowrap">{`${props.appCount} apps`}</div>
        </div>
      </TitleContainer>
      <OptionalBoundary>
        <Show when={canEdit()}>
          <div class="shrink-0">
            <a href={`/apps/new?repositoryID=${props.repository.id}`}>
              <div class="max-md:hidden">
                <Button
                  variants="border"
                  size="medium"
                  tooltip={{ content: 'このリポジトリからアプリケーションを作成します' }}
                >
                  Add New App
                </Button>
              </div>
              <div class="md:hidden">
                <Button
                  variants="border"
                  size="small"
                  tooltip={{ content: 'このリポジトリからアプリケーションを作成します' }}
                >
                  Add New App
                </Button>
              </div>
            </a>
          </div>
        </Show>
      </OptionalBoundary>
    </Container>
  )
}

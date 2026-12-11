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
        <a href={`/repos/${props.repository.id}`} class="overflow-hidden">
          <div class="h4-bold text-text-black truncate">{props.repository.name}</div>
        </a>
        <div class="caption-regular text-text-grey whitespace-nowrap">{`${props.appCount} apps`}</div>
      </TitleContainer>
      <OptionalBoundary>
        <Show when={canEdit()}>
          <div class="shrink-0">
            <a href={`/apps/new?repositoryID=${props.repository.id}`}>
              <Button
                variants="border"
                size="medium"
                aria-label="Add New App"
                tooltip={{ content: 'このリポジトリからアプリケーションを作成します' }}
              >
                <span class="max-md:hidden">Add New App</span>
                <div class="i-material-symbols:add text-2xl/6 md:hidden" />
              </Button>
            </a>
          </div>
        </Show>
      </OptionalBoundary>
    </Container>
  )
}

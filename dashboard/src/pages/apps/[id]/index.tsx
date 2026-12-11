import { createSignal, For, Loading, Show } from 'solid-js'
import { type Application, DeployType } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { SectionBoundary } from '/@/components/layouts/SectionBoundary'
import { styled } from '/@/components/styled-components'
import AppBranchResolution from '/@/components/templates/app/AppBranchResolution'
import AppDeployInfo from '/@/components/templates/app/AppDeployInfo'
import AppLatestBuilds from '/@/components/templates/app/AppLatestBuilds'
import { AppMetrics } from '/@/components/templates/app/AppMetrics'
import { ContainerLog } from '/@/components/templates/app/ContainerLog'
import {
  BranchSkeleton,
  DeploymentSkeleton,
  LogSkeleton,
  MetricsSkeleton,
  RowsSkeleton,
} from '/@/components/templates/Skeletons'
import { Bone } from '/@/components/UI/Bone'
import { Button } from '/@/components/UI/Button'
import { Indicator } from '/@/components/UI/Indicator'
import { useApplicationData } from '/@/features/application/data'
import { client } from '/@/libs/api'
import { createMutation } from '/@/libs/mutation'
import { keepFresh } from '/@/libs/recovery'
import { availableMetrics } from '/@/libs/session'
import { sleep } from '/@/libs/sleep'
import { toast } from '/@/libs/toast'

const MainViewContainer = styled('div', 'w-full bg-ui-primary px-8 pt-10 pb-18 max-md:px-4')

const MainView = styled('div', 'mx-auto flex w-full max-w-250 flex-col gap-8')

const Metrics = (props: { app: Application }) => {
  const [selected, setSelected] = createSignal<string>()
  const currentView = () => selected() ?? availableMetrics()[0]

  return (
    <div class="border-ui-border flex w-full flex-col gap-4 rounded-lg border px-5 py-4">
      <div class="indicator-group flex">
        <Indicator class="bg-transparency-primary-selected rounded-lg" />
        <For each={availableMetrics()}>
          {(metrics) => (
            <Button
              variants="text"
              size="medium"
              onClick={() => setSelected(metrics)}
              active={currentView() === metrics}
              data-indicated={currentView() === metrics ? 'active' : undefined}
            >
              {metrics}
            </Button>
          )}
        </For>
      </div>
      <div class="aspect-ratio-[960/464] bg-ui-secondary h-auto w-full rounded-lg">
        <Loading fallback={<Bone class="size-full rounded-lg" />}>
          <Show when={currentView()}>{(metrics) => <AppMetrics appID={props.app.id} metricsName={metrics()} />}</Show>
        </Loading>
      </div>
    </div>
  )
}

export default () => {
  const { app, builds, refetch, repo, hasPermission } = useApplicationData()

  const deployedBuild = () => builds().find((b) => b.id === app().currentBuild)

  // 起動と停止は互いに打ち消し合うので、一方の実行中はもう一方も受け付けない
  const toggle = createMutation(
    async (to: 'start' | 'stop') => {
      const id = app().id
      const wasRunning = app().running
      if (to === 'stop') {
        await client.stopApplication({ id })
        toast.success('アプリケーションを停止しました')
      } else {
        await client.startApplication({ id })
        toast.success(`アプリケーションを${wasRunning ? '再' : ''}起動しました`)
        // 非同期でビルドが開始されるので1秒程度待ってから再度リロード
        setTimeout(refetch, 1000)
      }
      await refetch()
    },
    (to) => `アプリケーションの${to === 'stop' ? '停止' : app().running ? '再起動' : '起動'}に失敗しました`,
    () => app().id,
  )

  const refreshCommit = createMutation(
    async () => {
      await client.refreshRepository({ repositoryId: repo().id })
      // バックエンド側で非同期で取得されるので1秒程度待ってからリロード
      await sleep(1000)
      await refetch()
    },
    'コミットの更新に失敗しました',
    () => app().id,
  )

  keepFresh(refetch, { every: 10000 })

  return (
    <div class="h-full w-full scrollbar-gutter-stable overflow-y-auto">
      <MainViewContainer class="bg-ui-background">
        <MainView>
          <SectionBoundary title="Deployment" skeleton={<DeploymentSkeleton />}>
            <AppDeployInfo
              app={app()}
              startApp={() => toggle.run('start')}
              stopApp={() => toggle.run('stop')}
              busy={toggle.pending()}
              deployedBuild={deployedBuild()}
              latestBuildId={builds()[0]?.id}
              hasPermission={hasPermission()}
            />
          </SectionBoundary>
        </MainView>
      </MainViewContainer>
      <MainViewContainer>
        <MainView>
          <SectionBoundary title="Branch Resolution" skeleton={<BranchSkeleton />}>
            <AppBranchResolution
              app={app()}
              refreshCommit={refreshCommit.run}
              refreshing={refreshCommit.pending()}
              hasPermission={hasPermission()}
            />
          </SectionBoundary>
          <SectionBoundary title="Latest Builds" skeleton={<RowsSkeleton count={4} />}>
            <AppLatestBuilds
              app={app()}
              startApp={() => toggle.run('start')}
              busy={toggle.pending()}
              sortedBuilds={builds()}
            />
          </SectionBoundary>
          <Show when={app().deployType === DeployType.RUNTIME}>
            <OptionalBoundary>
              <Show when={hasPermission()}>
                <SectionBoundary title="Usage" skeleton={<MetricsSkeleton />}>
                  <Metrics app={app()} />
                </SectionBoundary>
                <SectionBoundary title="Container Log" skeleton={<LogSkeleton />}>
                  <div class="border-ui-border w-full rounded-lg border px-5 py-4">
                    <ContainerLog appID={app().id} />
                  </div>
                </SectionBoundary>
              </Show>
            </OptionalBoundary>
          </Show>
        </MainView>
      </MainViewContainer>
    </div>
  )
}

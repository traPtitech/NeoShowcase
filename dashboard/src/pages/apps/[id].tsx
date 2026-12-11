import { Title } from '@solidjs/meta'
import { type RouteSectionProps, useIsRouting, useLocation, useParams } from '@solidjs/router'
import { Errored, Loading } from 'solid-js'
import { MainViewContainer } from '/@/components/layouts/MainView'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { PageBoundary } from '/@/components/layouts/PageBoundary'
import PendingContainer from '/@/components/layouts/PendingContainer'
import { WithNav } from '/@/components/layouts/WithNav'
import { AppNav } from '/@/components/templates/app/AppNav'
import SectionSkeleton from '/@/components/templates/SectionSkeleton'
import { StaleNotice } from '/@/components/templates/StaleNotice'
import Skeleton from '/@/components/UI/Skeleton'
import { TabIndicator, TabLink } from '/@/components/UI/TabRound'
import { ApplicationDataProvider, useApplicationData } from '/@/features/application/data'
import { createOutlet } from '/@/libs/motion/outlet'

const NavHeader = () => {
  const { app, repo } = useApplicationData()
  return (
    <Loading fallback={<Skeleton height={88} />}>
      <Title>{`${app().name} - Application - NeoShowcase`}</Title>
      <AppNav app={app()} repository={repo()} />
    </Loading>
  )
}

const Stale = () => {
  const { stale, refetch } = useApplicationData()
  return (
    <div class="mx-auto w-full max-w-250 px-8 [&:not(:empty)]:pb-4">
      <StaleNotice stale={stale()} onRetry={refetch} />
    </div>
  )
}

const tabPosition = (path: string) =>
  [/^$/, /^\/builds$/, /^\/builds\//, /^\/settings/].findIndex((tab) => tab.test(path))

export default (props: RouteSectionProps) => {
  const params = useParams<{ id: string }>()
  const isRouting = useIsRouting()
  const location = useLocation()
  const outlet = createOutlet(() => tabPosition(location.pathname.slice(`/apps/${params.id}`.length)))

  return (
    <ApplicationDataProvider id={params.id}>
      <WithNav.Container>
        <WithNav.Navs>
          <Errored fallback={(_error) => null}>
            <NavHeader />
          </Errored>
          <WithNav.Tabs>
            <TabLink href={`/apps/${params.id}`} end>
              <div class="i-material-symbols:insert-chart-outline shrink-0 text-2xl/6" />
              Info
            </TabLink>
            <TabLink href={`/apps/${params.id}/builds`}>
              <div class="i-material-symbols:history shrink-0 text-2xl/6" />
              Build History
            </TabLink>
            <TabLink href={`/apps/${params.id}/settings`}>
              <div class="i-material-symbols:settings-outline shrink-0 text-2xl/6" />
              Settings
            </TabLink>
            <TabIndicator />
          </WithNav.Tabs>
          <OptionalBoundary>
            <Stale />
          </OptionalBoundary>
        </WithNav.Navs>
        <WithNav.Body>
          <PageBoundary
            fallback={
              <MainViewContainer>
                <SectionSkeleton />
              </MainViewContainer>
            }
          >
            <PendingContainer isPending={isRouting()} {...outlet()}>
              {props.children}
            </PendingContainer>
          </PageBoundary>
        </WithNav.Body>
      </WithNav.Container>
    </ApplicationDataProvider>
  )
}

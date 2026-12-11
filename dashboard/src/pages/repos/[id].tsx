import { Title } from '@solidjs/meta'
import { type RouteSectionProps, useLocation, useParams } from '@solidjs/router'
import { Errored, Loading, Show } from 'solid-js'
import { PageBoundary, Recovering } from '/@/components/layouts/PageBoundary'
import { SlowNavigation } from '/@/components/layouts/SlowNavigation'
import { WithNav } from '/@/components/layouts/WithNav'
import { RepositoryNav } from '/@/components/templates/repo/RepositoryNav'
import { RepositoryTabs } from '/@/components/templates/repo/RepositoryTabs'
import { NavSkeleton, TabSkeleton } from '/@/components/templates/Skeletons'
import { RepositoryDataProvider, useRepositoryData } from '/@/features/repository/data'
import { isTransient } from '/@/libs/recovery'

const NavHeader = () => {
  const { repo } = useRepositoryData()
  return (
    <Loading fallback={<NavSkeleton />}>
      <Title>{`${repo().name} - Repository - NeoShowcase`}</Title>
      <RepositoryNav repository={repo()} />
    </Loading>
  )
}

/** Whether two pages are of the same resource. */
const isSame = (a: string, b: string) => a.split('/', 3).join('/') === b.split('/', 3).join('/')

/** Pages of the same key are panels of the settings, which replace each other by themselves. */
const tabKey = (path: string) => path.replace(/\/settings\/.*/, '/settings')

export default (props: RouteSectionProps) => {
  const params = useParams<{ id: string }>()
  const location = useLocation()

  return (
    <RepositoryDataProvider id={params.id}>
      <WithNav.Container>
        <WithNav.Navs>
          <Errored
            fallback={(err, reset) => (
              // other errors are the page's to show
              <Show when={isTransient(err())}>
                <Recovering error={err()} reset={reset}>
                  <NavSkeleton />
                </Recovering>
              </Show>
            )}
          >
            <NavHeader />
          </Errored>
          <RepositoryTabs id={params.id} />
        </WithNav.Navs>
        <WithNav.Body>
          <PageBoundary skeleton={<TabSkeleton path={location.pathname} />}>
            <SlowNavigation
              skeleton={(to, from) =>
                !isSame(to, from) || tabKey(to) === tabKey(from) ? undefined : <TabSkeleton path={to} />
              }
            >
              {props.children}
            </SlowNavigation>
          </PageBoundary>
        </WithNav.Body>
      </WithNav.Container>
    </RepositoryDataProvider>
  )
}

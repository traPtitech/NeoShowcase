import { Title } from '@solidjs/meta'
import { type Component, createMemo, Loading, Show } from 'solid-js'
import {
  type Application,
  GetApplicationsRequest_Scope,
  GetRepositoriesRequest_Scope,
  type Repository,
} from '/@/api/neoshowcase/protobuf/gateway_pb'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import PendingContainer from '/@/components/layouts/PendingContainer'
import { WithNav } from '/@/components/layouts/WithNav'
import { styled } from '/@/components/styled-components'
import { AppsNav } from '/@/components/templates/AppsNav'
import AppsFilter from '/@/components/templates/app/AppsFilter'
import { VirtualList } from '/@/components/templates/app/VirtualList'
import { RepositoryList } from '/@/components/templates/List'
import { AppsSkeleton } from '/@/components/templates/Skeletons'
import { Button } from '/@/components/UI/Button'
import { TabIndicator, TabRound } from '/@/components/UI/TabRound'
import { TextField } from '/@/components/UI/TextField'
import { client, getRepositoryCommits, learn } from '/@/libs/api'
import {
  allOrigins,
  allStatuses,
  filterRepositoriesWithApps,
  type RepositoryOrigin,
  sortItems,
} from '/@/libs/application'
import { createDeferredFetch } from '/@/libs/liveQuery'
import { createKeeper, keepFresh } from '/@/libs/recovery'
import { me } from '/@/libs/session'
import { createSessionSignal } from '/@/libs/storage'

const FilterContainer = styled('div', 'z-1 flex w-full items-center justify-center pt-10 pb-8')

type List = { scope: GetRepositoriesRequest_Scope; repos: Repository[]; apps: Application[] }

/** To show at once when one comes back to the page. */
const lastLists = new Map<GetRepositoriesRequest_Scope, List>()

export default () => {
  const [scope, setScope] = createSessionSignal('apps-scope', GetRepositoriesRequest_Scope.MINE)
  const [statuses, setStatuses] = createSessionSignal(
    'apps-statuses-v1',
    allStatuses.map((s) => s.value),
  )
  const [origin, setOrigin] = createSessionSignal<RepositoryOrigin[]>(
    'apps-repository-origin',
    allOrigins.map((o) => o.value),
  )
  const [query, setQuery] = createSessionSignal('apps-query', '')
  const [sort, setSort] = createSessionSignal<keyof typeof sortItems>('apps-sort', sortItems.desc.value)
  const [includeNoApp, setIncludeNoApp] = createSessionSignal('apps-include-no-app', false)

  // Deferred: switching the scope takes effect at once, and the list follows when its data is there. Meanwhile the
  // search and the filters keep working on the list on screen.
  const keep = createKeeper()
  const list = createDeferredFetch<List>(
    (prev) => {
      const repoScope = scope()
      const appScope =
        repoScope === GetRepositoriesRequest_Scope.MINE
          ? GetApplicationsRequest_Scope.MINE
          : GetApplicationsRequest_Scope.ALL
      return keep(
        Promise.all([client.getRepositories({ scope: repoScope }), client.getApplications({ scope: appScope })]).then(
          ([{ repositories: repos }, { applications: apps }]) => {
            learn({ repos, apps })
            const list = { scope: repoScope, repos, apps }
            lastLists.set(repoScope, list)
            return list
          },
        ),
        prev?.scope === repoScope ? prev : undefined,
        () => {
          list.refetch()
        },
      )
    },
    () => lastLists.get(scope()),
  )
  keepFresh(list.refetch)
  const repos = () => list().repos
  const apps = () => list().apps
  // Commits of all apps (not only the filtered ones) so that changing filters does not refetch.
  const commits = createDeferredFetch(() => getRepositoryCommits(apps().map((a) => a.commit)))

  const allRepoWithApps = createMemo(() =>
    filterRepositoriesWithApps(
      repos(),
      apps(),
      allStatuses.map((s) => s.value),
      allOrigins.map((o) => o.value),
      true,
      'desc',
    ),
  )
  const filteredRepos = createMemo(() => {
    const q = query().toLowerCase()
    const list = filterRepositoriesWithApps(repos(), apps(), statuses(), origin(), includeNoApp(), sort())
    if (q === '') return list
    return list.filter(
      (r) => r.repo.name.toLowerCase().includes(q) || r.apps.some((a) => a.name.toLowerCase().includes(q)),
    )
  })
  const scopeChanging = () => list().scope !== scope()

  const ScopeTab: Component<{ scope: GetRepositoriesRequest_Scope; label: string }> = (props) => (
    <TabRound state={props.scope === scope() ? 'active' : 'default'} onClick={() => setScope(props.scope)}>
      <div class="i-material-symbols:deployed-code-outline shrink-0 text-2xl/6" />
      {props.label}
    </TabRound>
  )

  return (
    // virtua keeps the scroll position itself when measured rows change size; browser scroll anchoring would shift it twice.
    <div class="h-full" style={{ 'overflow-anchor': 'none' }}>
      <WithNav.Container>
        <Title>Apps - NeoShowcase</Title>
        <WithNav.Navs>
          <AppsNav />
          <WithNav.Tabs>
            <ScopeTab scope={GetRepositoriesRequest_Scope.MINE} label="My Apps" />
            <ScopeTab scope={GetRepositoriesRequest_Scope.PUBLIC} label="All Apps" />
            <OptionalBoundary>
              <Show when={me().admin}>
                <ScopeTab scope={GetRepositoriesRequest_Scope.ALL} label="All Apps (admin)" />
              </Show>
            </OptionalBoundary>
            <TabIndicator />
            <a href="/apps/new" class="right-0 ml-auto max-md:sticky">
              <Button
                variants="primary"
                size="medium"
                aria-label="Add New App"
                leftIcon={<div class="i-material-symbols:add shrink-0 text-2xl/6" />}
              >
                <span class="max-md:hidden">Add New App</span>
              </Button>
            </a>
          </WithNav.Tabs>
        </WithNav.Navs>
        <WithNav.Body>
          <div class="bg-ui-background flex h-full w-full flex-col px-[max(calc(50%-500px),32px)] max-md:px-4">
            <FilterContainer>
              <TextField
                placeholder="Search"
                value={query()}
                onInput={(e) => setQuery(e.currentTarget.value)}
                leftIcon={<div class="i-material-symbols:search shrink-0 text-2xl/6" />}
                rightIcon={
                  <Loading>
                    <AppsFilter
                      allRepoWithApps={allRepoWithApps()}
                      statuses={statuses()}
                      setStatues={setStatuses}
                      origin={origin()}
                      setOrigin={setOrigin}
                      sort={sort()}
                      setSort={setSort}
                      includeNoApp={includeNoApp()}
                      setIncludeNoApp={setIncludeNoApp}
                    />
                  </Loading>
                }
              />
            </FilterContainer>
            <Loading fallback={<AppsSkeleton />}>
              <PendingContainer isPending={scopeChanging()}>
                <Show
                  when={filteredRepos().length > 0}
                  fallback={
                    <div class="text-text-black mt-32 flex flex-col items-center justify-center gap-4">
                      <div class="i-material-symbols:search text-20/20 shrink-0" />
                      <span class="font-bold">No Apps Found</span>
                    </div>
                  }
                >
                  {/* Only the repositories near the viewport are mounted: mounting every row of every app takes seconds. */}
                  <VirtualList
                    data={filteredRepos()}
                    startMargin={287} // height of the navigation and the search bar above the list
                  >
                    {(r) => (
                      <div class="mb-10">
                        <RepositoryList repository={r.repo} apps={r.apps} commits={commits()} />
                      </div>
                    )}
                  </VirtualList>
                </Show>
              </PendingContainer>
            </Loading>
          </div>
        </WithNav.Body>
      </WithNav.Container>
    </div>
  )
}

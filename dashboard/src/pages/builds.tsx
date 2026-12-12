import { timestampDate } from '@bufbuild/protobuf/wkt'
import { Title } from '@solidjs/meta'
import { createMemo, Loading, Show } from 'solid-js'
import { type Application, type Build, GetApplicationsRequest_Scope } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { MainViewContainer } from '/@/components/layouts/MainView'
import { WithNav } from '/@/components/layouts/WithNav'
import { BuildList, List } from '/@/components/templates/List'
import { Nav } from '/@/components/templates/Nav'
import { RowsSkeleton } from '/@/components/templates/Skeletons'
import { client, getRepositoryCommits, learn } from '/@/libs/api'
import { createDeferredFetch } from '/@/libs/liveQuery'
import { createKeeper, keepFresh } from '/@/libs/recovery'

const queuedAtMillis = (b: Build) => (b.queuedAt ? timestampDate(b.queuedAt).getTime() : 0)

/** To show at once when one comes back to the page. */
let lastApps: Application[] | undefined
let lastBuilds: Build[] | undefined

export default () => {
  const keepApps = createKeeper()
  const apps = createDeferredFetch<Application[]>(
    (last) =>
      keepApps(
        client.getApplications({ scope: GetApplicationsRequest_Scope.ALL }).then((res) => {
          learn({ apps: res.applications })
          lastApps = res.applications
          return res.applications
        }),
        last,
        () => {
          apps.refetch()
        },
      ),
    () => lastApps,
  )
  const keepBuilds = createKeeper()
  const builds = createDeferredFetch<Build[]>(
    (last) =>
      keepBuilds(
        client.getAllBuilds({ limit: 100 }).then((res) => {
          lastBuilds = res.builds.toSorted((a, b) => queuedAtMillis(b) - queuedAtMillis(a))
          return lastBuilds
        }),
        last,
        () => {
          builds.refetch()
        },
      ),
    () => lastBuilds,
  )
  keepFresh(() => {
    apps.refetch()
    builds.refetch()
  })
  const commits = createDeferredFetch(() => getRepositoryCommits(builds().map((b) => b.commit)))

  const appsById = createMemo(() => new Map(apps().map((a) => [a.id, a])))
  const rows = createMemo(() => builds().map((build) => ({ build })))

  return (
    <WithNav.Container>
      <Title>Build Queue - NeoShowcase</Title>
      <WithNav.Navs>
        <Nav title="Build Queue" />
      </WithNav.Navs>
      <WithNav.Body>
        <MainViewContainer background="grey">
          <Loading fallback={<RowsSkeleton count={15} />}>
            <Show
              when={rows().length > 0}
              fallback={
                <List.Container>
                  <List.PlaceHolder>
                    <div class="i-material-symbols:deployed-code-outline text-20/20 shrink-0" />
                    No Builds
                  </List.PlaceHolder>
                </List.Container>
              }
            >
              <BuildList builds={rows()} commits={commits()} appOf={(build) => appsById().get(build.applicationId)} />
            </Show>
          </Loading>
        </MainViewContainer>
      </WithNav.Body>
    </WithNav.Container>
  )
}

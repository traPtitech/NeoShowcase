import { timestampDate } from '@bufbuild/protobuf/wkt'
import { Title } from '@solidjs/meta'
import { createMemo, Loading, Show } from 'solid-js'
import { type Application, type Build, GetApplicationsRequest_Scope } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { MainViewContainer } from '/@/components/layouts/MainView'
import { WithNav } from '/@/components/layouts/WithNav'
import { BuildList, List } from '/@/components/templates/List'
import { Nav } from '/@/components/templates/Nav'
import { RowsSkeleton } from '/@/components/templates/Skeletons'
import { client, getRepositoryCommits } from '/@/libs/api'
import { createDeferredFetch } from '/@/libs/liveQuery'
import { createKeeper, keepFresh } from '/@/libs/recovery'

const queuedAtMillis = (b: Build) => (b.queuedAt ? timestampDate(b.queuedAt).getTime() : 0)

export default () => {
  const keepApps = createKeeper()
  const apps = createDeferredFetch<Application[]>((last) =>
    keepApps(
      client.getApplications({ scope: GetApplicationsRequest_Scope.ALL }).then((res) => res.applications),
      last,
      () => {
        apps.refetch()
      },
    ),
  )
  const keepBuilds = createKeeper()
  const builds = createDeferredFetch<Build[]>((last) =>
    keepBuilds(
      client
        .getAllBuilds({ limit: 100 })
        .then((res) => res.builds.toSorted((a, b) => queuedAtMillis(b) - queuedAtMillis(a))),
      last,
      () => {
        builds.refetch()
      },
    ),
  )
  keepFresh(() => {
    apps.refetch()
    builds.refetch()
  })
  const commits = createDeferredFetch(() => getRepositoryCommits(builds().map((b) => b.commit)))

  const rows = createMemo(() => {
    const appMap = new Map(apps().map((a) => [a.id, a]))
    return builds().map((build) => ({ build, app: appMap.get(build.applicationId) }))
  })

  return (
    <WithNav.Container>
      <Title>Build Queue - NeoShowcase</Title>
      <WithNav.Navs>
        <Nav title="Build Queue" />
      </WithNav.Navs>
      <WithNav.Body>
        <MainViewContainer background="grey">
          <Loading fallback={<RowsSkeleton count={8} />}>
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
              <BuildList builds={rows()} commits={commits()} />
            </Show>
          </Loading>
        </MainViewContainer>
      </WithNav.Body>
    </WithNav.Container>
  )
}

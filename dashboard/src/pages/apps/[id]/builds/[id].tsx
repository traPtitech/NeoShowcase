import { Title } from '@solidjs/meta'
import { useLocation, useParams } from '@solidjs/router'
import { For, Show } from 'solid-js'
import { DataTable } from '/@/components/layouts/DataTable'
import { MainViewContainer } from '/@/components/layouts/MainView'
import { Measured } from '/@/components/layouts/Measured'
import { OptionalBoundary } from '/@/components/layouts/OptionalBoundary'
import { SectionBoundary } from '/@/components/layouts/SectionBoundary'
import { ArtifactRow } from '/@/components/templates/build/ArtifactRow'
import { BuildLog } from '/@/components/templates/build/BuildLog'
import BuildStatusTable from '/@/components/templates/build/BuildStatusTable'
import { RuntimeImageRow } from '/@/components/templates/build/RuntimeImageRow'
import { List } from '/@/components/templates/List'
import { LogSkeleton } from '/@/components/templates/Skeletons'
import { useApplicationData } from '/@/features/application/data'
import { getBuild, getRepositoryCommits, known, revalidateBuild } from '/@/libs/api'
import { createDeferredFetch, createLiveQuery } from '/@/libs/liveQuery'
import { keepFresh } from '/@/libs/recovery'

export default () => {
  const location = useLocation()
  const params = useParams<{ buildID: string }>()
  const { app, repo, hasPermission, refetch: refetchApp } = useApplicationData()

  const build = createLiveQuery(() => params.buildID, getBuild, known.build)
  const commits = createDeferredFetch(() => getRepositoryCommits([build().commit]))

  const refetch = async () => {
    const id = params.buildID
    revalidateBuild(id)
    await Promise.allSettled([getBuild(id), refetchApp()])
  }

  keepFresh(refetch)

  return (
    <MainViewContainer>
      <Title>{`${app().name} - Build - NeoShowcase`}</Title>
      <div class="flex w-full flex-col gap-8">
        <DataTable.Container>
          <DataTable.Title>Build Status</DataTable.Title>
          <Measured path={location.pathname} name="Build Status">
            <BuildStatusTable
              app={app()}
              repo={repo()}
              build={build()}
              commit={commits()[build().commit]}
              refetch={refetch}
              hasPermission={hasPermission()}
            />
          </Measured>
        </DataTable.Container>
        <Show when={build().artifacts.length > 0}>
          <DataTable.Container>
            <DataTable.Title>Artifacts</DataTable.Title>
            <List.Container>
              <For each={build().artifacts} keyed={(artifact) => artifact.id}>
                {(artifact) => <ArtifactRow artifact={artifact()} />}
              </For>
            </List.Container>
          </DataTable.Container>
        </Show>
        <Show when={build().runtimeImage}>
          {(image) => (
            <DataTable.Container>
              <DataTable.Title>Artifact</DataTable.Title>
              <List.Container>
                <RuntimeImageRow image={image()} />
              </List.Container>
            </DataTable.Container>
          )}
        </Show>
        <OptionalBoundary>
          <Show when={hasPermission()}>
            <SectionBoundary title="Build Log" skeleton={<LogSkeleton />}>
              <div class="border-ui-border w-full rounded-lg border px-5 py-4">
                <BuildLog buildID={build().id} finished={build().finishedAt?.valid ?? false} refetch={refetch} />
              </div>
            </SectionBoundary>
          </Show>
        </OptionalBoundary>
      </div>
    </MainViewContainer>
  )
}

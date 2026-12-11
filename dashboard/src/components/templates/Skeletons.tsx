import { Dynamic } from '@solidjs/web'
import { type Component, type ParentComponent, Repeat, Show } from 'solid-js'
import { DataTable } from '../layouts/DataTable'
import FormBox from '../layouts/FormBox'
import { MainViewContainer } from '../layouts/MainView'
import { SideView } from '../layouts/SideView'
import { WithNav } from '../layouts/WithNav'
import { Bone, BoneText } from '../UI/Bone'
import { List } from './List'
import { Nav } from './Nav'

/**
 * What is shown in place of data that is loading. Each is made of the layout components of what it stands for, and
 * known texts (headings) are already there, so that nothing jumps when the data arrives.
 */

// --- Parts

export const AppRowSkeleton: Component<{ dark?: boolean }> = (props) => (
  <div class={['w-full p-4 pl-5', props.dark ? 'bg-ui-secondary' : 'bg-ui-primary']}>
    <div class="flex w-full items-center gap-2">
      <Bone class="size-6 shrink-0 rounded-full" />
      <BoneText class="h4-regular w-40" />
      <BoneText class="caption-regular ml-auto w-20" />
    </div>
    <div class="caption-regular flex w-full pl-8">
      <BoneText class="w-60" />
    </div>
  </div>
)

const RepositoryRowSkeleton = () => (
  <div class="bg-ui-primary flex h-19 w-full items-center gap-2 p-4 pl-5">
    <Bone class="size-6 shrink-0 rounded-full" />
    <BoneText class="h4-bold w-50" />
  </div>
)

export const AppsSkeleton = () => (
  <div>
    <Repeat count={3}>
      {(i) => (
        <div class="mb-10">
          <List.Container>
            <RepositoryRowSkeleton />
            <Repeat count={(i % 2) + 1}>{() => <AppRowSkeleton dark />}</Repeat>
          </List.Container>
        </div>
      )}
    </Repeat>
  </div>
)

/** Rows of apps or builds, which look the same. */
export const RowsSkeleton: Component<{ count: number }> = (props) => (
  <List.Container>
    <Repeat count={props.count}>{() => <AppRowSkeleton />}</Repeat>
  </List.Container>
)

const InfoRow: Component<{ class?: string }> = (props) => (
  <div class={['bg-ui-primary flex w-full flex-col px-5 py-4', props.class]}>
    <BoneText class="text-medium w-30" />
    <BoneText class="text-regular w-60 max-w-full" />
  </div>
)

export const DeploymentSkeleton = () => (
  <div class="border-ui-border bg-ui-border grid w-full grid-cols-[1fr_2fr] gap-0.25 overflow-hidden rounded-lg border max-md:grid-cols-1">
    <div class="h3-medium bg-ui-primary flex min-h-50 flex-col items-center justify-center gap-2">
      <Bone class="size-16 rounded-full" />
      <BoneText class="w-24" />
    </div>
    <div class="grid w-full gap-0.25">
      <Repeat count={4}>{() => <InfoRow />}</Repeat>
    </div>
  </div>
)

export const CommitLinesSkeleton = () => (
  <div>
    <BoneText class="w-60 max-w-full" />
    <BoneText class="caption-regular w-40" />
  </div>
)

export const BranchSkeleton = () => (
  <List.Container>
    <List.Row>
      <div class="text-regular flex w-full flex-col gap-1">
        <BoneText class="w-40" />
        <CommitLinesSkeleton />
      </div>
    </List.Row>
  </List.Container>
)

const Card: ParentComponent = (props) => (
  <div class="border-ui-border w-full rounded-lg border px-5 py-4">{props.children}</div>
)

export const MetricsSkeleton = () => (
  <Card>
    <div class="flex w-full flex-col gap-4">
      <div class="flex h-11 items-center gap-4">
        <Bone class="h-8 w-16 rounded-lg" />
        <Bone class="h-8 w-16 rounded-lg" />
      </div>
      <div class="aspect-ratio-[960/464] w-full">
        <Bone class="size-full rounded-lg" />
      </div>
    </div>
  </Card>
)

export const LogSkeleton = () => <Bone class="h-125 w-full rounded" />

const BuildStatusSkeleton = () => (
  <List.Container>
    <div class="bg-ui-secondary flex h-14 w-full items-center gap-1 px-5 py-4">
      <Bone class="size-6 rounded-full" />
      <BoneText class="text-medium w-24" />
    </div>
    <div class="bg-ui-primary flex w-full flex-col px-5 py-4">
      <BoneText class="text-medium w-30" />
      <CommitLinesSkeleton />
    </div>
    <List.Columns>
      <InfoRow />
      <InfoRow />
    </List.Columns>
    <List.Columns>
      <InfoRow />
      <InfoRow />
    </List.Columns>
  </List.Container>
)

export const SshKeysSkeleton = () => (
  <DataTable.Container>
    <div class="flex w-full items-end justify-between">
      <DataTable.Titles>
        <DataTable.Title>SSH Public Keys</DataTable.Title>
        <DataTable.SubTitle>SSH鍵はruntimeアプリケーションのコンテナにssh接続するときに使います</DataTable.SubTitle>
      </DataTable.Titles>
      <Bone class="h-11 w-46 rounded-lg" />
    </div>
    <List.Container>
      <InfoRow class="h-27" />
    </List.Container>
  </DataTable.Container>
)

export const RepositoryChoicesSkeleton = () => (
  <div class="divide-ui-border flex w-full flex-col divide-y">
    <Repeat count={4}>
      {() => (
        <div class="bg-ui-primary flex w-full flex-col gap-0.5 p-4">
          <div class="flex items-center gap-2">
            <Bone class="size-6 rounded-full" />
            <BoneText class="h4-bold w-40" />
          </div>
          <BoneText class="caption-regular ml-8 w-70 max-w-full" />
        </div>
      )}
    </Repeat>
  </div>
)

// --- Panels of the settings

const FormSkeleton: Component<{ fields: number }> = (props) => (
  <FormBox.Container>
    <FormBox.Forms>
      <Repeat count={props.fields}>
        {() => (
          <div class="text-bold flex w-full flex-col gap-2">
            <BoneText class="w-32" />
            <Bone class="h-12 w-full rounded-lg" />
          </div>
        )}
      </Repeat>
    </FormBox.Forms>
    <FormBox.Actions>
      <Bone class="h-8 w-14 rounded-lg" />
    </FormBox.Actions>
  </FormBox.Container>
)

const DeleteSkeleton = () => (
  <FormBox.Container>
    <FormBox.Forms>
      <div class="flex flex-col gap-2">
        <BoneText class="text-bold w-40" />
        <BoneText class="caption-regular w-60 max-w-full" />
      </div>
    </FormBox.Forms>
    <FormBox.Actions>
      <Bone class="h-8 w-36 rounded-lg" />
    </FormBox.Actions>
  </FormBox.Container>
)

const EnvVarsSkeleton = () => (
  <FormBox.Container>
    <FormBox.Forms>
      <div class="grid w-full grid-cols-2 gap-x-6 gap-y-2">
        <BoneText class="text-bold w-10" />
        <BoneText class="text-bold w-12" />
        <Repeat count={6}>{() => <Bone class="h-12 rounded-lg" />}</Repeat>
      </div>
    </FormBox.Forms>
    <FormBox.Actions>
      <Bone class="h-8 w-14 rounded-lg" />
    </FormBox.Actions>
  </FormBox.Container>
)

const OwnersSkeleton = () => (
  <>
    <div class="flex items-center gap-4">
      <Bone class="h-12 w-full rounded-lg" />
      <Bone class="h-11 w-37 shrink-0 rounded-lg" />
    </div>
    <div class="border-ui-border w-full rounded-lg border">
      <Repeat count={2}>
        {() => (
          <div class="border-ui-border flex h-24 w-full items-center gap-2 px-5 py-4 [&:not(:last-child)]:border-b">
            <Bone class="size-8 rounded-full" />
            <BoneText class="text-medium w-30" />
          </div>
        )}
      </Repeat>
    </div>
  </>
)

/** The panels of the settings, by the path below `/settings/`. */
const panels: Record<string, { title: string; subtitle?: boolean; body: Component<{ path: string }> }> = {
  '': {
    title: 'General',
    body: (props) => (
      <>
        <FormSkeleton fields={props.path.startsWith('/apps') ? 2 : 1} />
        <DeleteSkeleton />
      </>
    ),
  },
  build: { title: 'Build', body: () => <FormSkeleton fields={4} /> },
  urls: { title: 'URLs', body: () => <FormSkeleton fields={2} /> },
  portForwarding: { title: 'Port Forwarding', subtitle: true, body: () => <FormSkeleton fields={1} /> },
  envVars: { title: 'Environment Variables', body: EnvVarsSkeleton },
  authorization: { title: 'Authorization', body: () => <FormSkeleton fields={2} /> },
  owners: { title: 'Owners', subtitle: true, body: OwnersSkeleton },
}

const below = (path: string, parent: string) => path.split(parent)[1]?.replace(/^\//, '') ?? ''

/** @param props.path of the page, e.g. `/apps/:id/settings/urls` */
export const SettingsPanelSkeleton: Component<{ path: string }> = (props) => {
  const panel = () => panels[below(props.path, '/settings')] ?? panels['']
  return (
    <DataTable.Container>
      <DataTable.Title>{panel().title}</DataTable.Title>
      <Show when={panel().subtitle}>
        <DataTable.SubTitle>
          <BoneText class="w-80 max-w-full" />
        </DataTable.SubTitle>
      </Show>
      <Dynamic component={panel().body} path={props.path} />
    </DataTable.Container>
  )
}

// --- Pages

const Section: ParentComponent<{ title: string }> = (props) => (
  <DataTable.Container>
    <DataTable.Title>{props.title}</DataTable.Title>
    {props.children}
  </DataTable.Container>
)

const SettingsSkeleton: Component<{ path: string }> = (props) => (
  <MainViewContainer>
    <SideView.Container>
      <SideView.Side>
        <Repeat count={props.path.startsWith('/apps') ? 6 : 3}>
          {() => (
            <div class="flex h-11 items-center gap-1 px-4">
              <Bone class="size-6 rounded" />
              <BoneText class="text-bold w-28" />
            </div>
          )}
        </Repeat>
      </SideView.Side>
      <SideView.Main>
        <SettingsPanelSkeleton path={props.path} />
      </SideView.Main>
    </SideView.Container>
  </MainViewContainer>
)

/** What is below the tabs of an app or a repository. */
export const TabSkeleton: Component<{ path: string }> = (props) => {
  const isApp = () => props.path.startsWith('/apps/')
  const tab = () => props.path.split('/').slice(3)
  return (
    <Show when={tab()[0] !== 'settings'} fallback={<SettingsSkeleton path={props.path} />}>
      <Show
        when={tab()[0] === 'builds'}
        fallback={
          <Show when={isApp()} fallback={<RepositoryInfoSkeleton />}>
            <AppInfoSkeleton />
          </Show>
        }
      >
        <MainViewContainer>
          <Show
            when={tab()[1]}
            fallback={
              <Section title="Builds">
                <RowsSkeleton count={6} />
              </Section>
            }
          >
            <Section title="Build Status">
              <BuildStatusSkeleton />
            </Section>
          </Show>
        </MainViewContainer>
      </Show>
    </Show>
  )
}

const AppInfoSkeleton = () => (
  <div class="h-full w-full scrollbar-gutter-stable overflow-y-auto">
    <div class="bg-ui-background w-full px-8 pt-10 pb-18 max-md:px-4">
      <div class="mx-auto w-full max-w-250">
        <Section title="Deployment">
          <DeploymentSkeleton />
        </Section>
      </div>
    </div>
    <div class="bg-ui-primary w-full px-8 pt-10 pb-18 max-md:px-4">
      <div class="mx-auto flex w-full max-w-250 flex-col gap-8">
        <Section title="Branch Resolution">
          <BranchSkeleton />
        </Section>
        <Section title="Latest Builds">
          <RowsSkeleton count={4} />
        </Section>
      </div>
    </div>
  </div>
)

const RepositoryInfoSkeleton = () => (
  <MainViewContainer>
    <div class="flex w-full flex-col gap-8">
      <DataTable.Container>
        <DataTable.Title>
          Apps
          <Bone class="h-11 w-39 rounded-lg" />
        </DataTable.Title>
        <RowsSkeleton count={1} />
      </DataTable.Container>
      <Section title="Information">
        <List.Container>
          <InfoRow />
          <InfoRow />
        </List.Container>
      </Section>
    </div>
  </MainViewContainer>
)

/** The name of an app or a repository. */
export const NavSkeleton: Component<{ app?: boolean }> = (props) => (
  <Nav title={<BoneText class="w-60" />} icon={<Bone class="size-10 shrink-0 rounded-lg" />}>
    <Show when={props.app}>
      <BoneText class="text-regular mt-1 w-50" />
    </Show>
  </Nav>
)

const TabsSkeleton: Component<{ count: number }> = (props) => (
  <WithNav.Tabs>
    <Repeat count={props.count}>{() => <Bone class="h-11 w-32 rounded-full" />}</Repeat>
  </WithNav.Tabs>
)

/** What is below the header. */
export const PageSkeleton: Component<{ path: string }> = (props) => {
  const title = () => ({ '/apps': 'Apps', '/builds': 'Build Queue', '/settings': 'Settings' })[props.path]
  const isResource = () => /^\/(apps|repos)\/(?!new$)/.test(props.path)
  const isApp = () => props.path.startsWith('/apps/')
  return (
    <WithNav.Container>
      <WithNav.Navs>
        <Show when={isResource()} fallback={<Nav title={title() ?? <BoneText class="w-60" />} />}>
          <NavSkeleton app={isApp()} />
        </Show>
        <Show when={isResource() || props.path === '/apps'}>
          <TabsSkeleton count={isApp() ? 3 : 2} />
        </Show>
      </WithNav.Navs>
      <WithNav.Body>
        <Show when={!isResource()} fallback={<TabSkeleton path={props.path} />}>
          <Show
            when={props.path === '/apps'}
            fallback={
              <MainViewContainer background={props.path === '/settings' ? 'white' : 'grey'}>
                <Show
                  when={props.path === '/settings'}
                  fallback={props.path === '/builds' ? <RowsSkeleton count={8} /> : <FormSkeleton fields={4} />}
                >
                  <SshKeysSkeleton />
                </Show>
              </MainViewContainer>
            }
          >
            <div class="bg-ui-background h-full w-full px-[max(calc(50%-500px),32px)] pt-10 max-md:px-4">
              <Bone class="mb-8 h-12 w-full rounded-lg" />
              <AppsSkeleton />
            </div>
          </Show>
        </Show>
      </WithNav.Body>
    </WithNav.Container>
  )
}

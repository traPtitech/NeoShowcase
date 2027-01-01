import { Dynamic, type JSX } from '@solidjs/web'
import { type Component, For, Match, type ParentComponent, Repeat, Show, Switch } from 'solid-js'
import { createAppSteps as steps } from '/@/features/application/steps'
import { DataTable } from '../layouts/DataTable'
import FormBox from '../layouts/FormBox'
import { MainViewContainer } from '../layouts/MainView'
import { Reserved } from '../layouts/Measured'
import { SideView } from '../layouts/SideView'
import { WithNav } from '../layouts/WithNav'
import { Bone, BoneText } from '../UI/Bone'
import { Progress } from '../UI/StepProgress'
import { TabRound } from '../UI/TabRound'
import { AddNewAppButton, AppsNav } from './AppsNav'
import { AppSettingsMenu } from './app/AppSettingsMenu'
import { AppTabs } from './app/AppTabs'
import { List } from './List'
import { Nav } from './Nav'
import { RepositorySettingsMenu } from './repo/RepositorySettingsMenu'
import { RepositoryTabs } from './repo/RepositoryTabs'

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

const InfoRow: Component<{ class?: string; title?: string }> = (props) => (
  <div class={['bg-ui-primary flex w-full flex-col px-5 py-4', props.class]}>
    <List.RowTitle>{props.title ?? <BoneText class="w-30" />}</List.RowTitle>
    <BoneText class="text-regular w-60 max-w-full" />
  </div>
)

export const DeploymentSkeleton = () => (
  <div class="border-ui-border bg-ui-border grid w-full grid-cols-[minmax(0,1fr)_minmax(0,2fr)] gap-0.25 overflow-hidden rounded-lg border max-md:grid-cols-1">
    <div class="h3-medium bg-ui-primary flex min-h-59 flex-col items-center justify-center gap-2">
      <Bone class="size-16 rounded-full" />
      <BoneText class="w-24" />
    </div>
    <div class="grid w-full gap-0.25">
      <InfoRow title="Deploy Type" />
      <InfoRow title="Source Commit" />
      <InfoRow title="URLs" />
      <InfoRow />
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
    <List.Row class="max-md:flex-wrap max-md:justify-end">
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

export const LogSkeleton = () => (
  <Card>
    <Bone class="h-125 w-full rounded" />
  </Card>
)

const BuildStatusSkeleton = () => (
  <List.Container>
    <div class="bg-ui-secondary flex h-14 w-full items-center gap-1 px-5 py-4">
      <Bone class="size-6 rounded-full" />
      <BoneText class="text-medium w-24" />
    </div>
    <div class="bg-ui-primary flex w-full flex-col px-5 py-4">
      <List.RowTitle>Source Commit</List.RowTitle>
      <CommitLinesSkeleton />
    </div>
    <List.Columns>
      <InfoRow title="キュー登録時刻" />
      <InfoRow title="ビルド開始時刻" />
    </List.Columns>
    <List.Columns>
      <InfoRow title="ビルド終了時刻" />
      <InfoRow title="ビルド時間" />
    </List.Columns>
  </List.Container>
)

export const SshKeysSkeleton = () => (
  <DataTable.Container>
    <div class="flex w-full flex-wrap items-end justify-between gap-2">
      <DataTable.Titles>
        <DataTable.Title>SSH Public Keys</DataTable.Title>
        <DataTable.SubTitle>SSH鍵はruntimeアプリケーションのコンテナにssh接続するときに使います</DataTable.SubTitle>
      </DataTable.Titles>
      <Bone class="h-11 w-46 rounded-lg" />
    </div>
    <List.Container>
      <InfoRow class="h-100" />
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
      <div class="grid w-full grid-cols-2 gap-x-6 gap-y-2 max-md:gap-x-2">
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
const panels: Record<
  string,
  { title: string; subtitle?: (path: string) => JSX.Element; body: Component<{ path: string }> }
> = {
  '': {
    title: 'General',
    body: (props) => (
      <>
        <FormSkeleton fields={props.path.startsWith('/apps') ? 2 : 1} />
        <DeleteSkeleton />
      </>
    ),
  },
  build: { title: 'Build', body: () => <FormSkeleton fields={7} /> },
  urls: { title: 'URLs', body: () => <FormSkeleton fields={2} /> },
  portForwarding: {
    title: 'Port Forwarding',
    subtitle: () => 'TCP/UDPポート公開設定 (複数設定可能)',
    body: () => <FormSkeleton fields={1} />,
  },
  envVars: { title: 'Environment Variables', body: EnvVarsSkeleton },
  authorization: { title: 'Authorization', body: () => <FormSkeleton fields={2} /> },
  owners: {
    title: 'Owners',
    subtitle: (path) =>
      path.startsWith('/apps')
        ? 'オーナーはアプリ設定の変更, アプリログ/メトリクスの閲覧, 環境変数の閲覧, ビルドログの閲覧が可能になります'
        : 'オーナーはリポジトリ設定の変更が可能になります',
    body: OwnersSkeleton,
  },
}

const idOf = (path: string) => path.split('/')[2] ?? ''

const below = (path: string, parent: string) => path.split(parent)[1]?.replace(/^\//, '') ?? ''

/** @param props.path of the page, e.g. `/apps/:id/settings/urls` */
export const SettingsPanelSkeleton: Component<{ path: string }> = (props) => {
  const panel = () => panels[below(props.path, '/settings')] ?? panels['']
  return (
    <Reserved path={props.path} name="panel">
      <DataTable.Container>
        <DataTable.Title>{panel().title}</DataTable.Title>
        <Show when={panel().subtitle}>
          {(subtitle) => <DataTable.SubTitle>{subtitle()(props.path)}</DataTable.SubTitle>}
        </Show>
        <Dynamic component={panel().body} path={props.path} />
      </DataTable.Container>
    </Reserved>
  )
}

// --- Pages

const Section: ParentComponent<{ title: string; path: string }> = (props) => (
  <DataTable.Container>
    <DataTable.Title>{props.title}</DataTable.Title>
    <Reserved path={props.path} name={props.title}>
      {props.children}
    </Reserved>
  </DataTable.Container>
)

const SettingsSkeleton: Component<{ path: string }> = (props) => (
  <MainViewContainer>
    <SideView.Container>
      <SideView.Side>
        <Show when={props.path.startsWith('/apps')} fallback={<RepositorySettingsMenu id={idOf(props.path)} />}>
          <AppSettingsMenu id={idOf(props.path)} />
        </Show>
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
          <Show when={isApp()} fallback={<RepositoryInfoSkeleton path={props.path} />}>
            <AppInfoSkeleton path={props.path} />
          </Show>
        }
      >
        <MainViewContainer>
          <Show
            when={tab()[1]}
            fallback={
              <Section path={props.path} title="Builds">
                <RowsSkeleton count={10} />
              </Section>
            }
          >
            <Section path={props.path} title="Build Status">
              <BuildStatusSkeleton />
            </Section>
          </Show>
        </MainViewContainer>
      </Show>
    </Show>
  )
}

const AppInfoSkeleton: Component<{ path: string }> = (props) => (
  <div class="w-full">
    <div class="bg-ui-background w-full px-8 pt-10 pb-18 max-md:px-4">
      <div class="mx-auto w-full max-w-250">
        <Section path={props.path} title="Deployment">
          <DeploymentSkeleton />
        </Section>
      </div>
    </div>
    <div class="bg-ui-primary w-full px-8 pt-10 pb-18 max-md:px-4">
      <div class="mx-auto flex w-full max-w-250 flex-col gap-8">
        <Section path={props.path} title="Branch Resolution">
          <BranchSkeleton />
        </Section>
        <Section path={props.path} title="Latest Builds">
          <RowsSkeleton count={4} />
        </Section>
      </div>
    </div>
  </div>
)

const RepositoryInfoSkeleton: Component<{ path: string }> = (props) => (
  <MainViewContainer>
    <div class="flex w-full flex-col gap-8">
      <DataTable.Container>
        <DataTable.Title>
          Apps
          <Bone class="h-11 w-39 rounded-lg" />
        </DataTable.Title>
        <Reserved path={props.path} name="Apps">
          <RowsSkeleton count={1} />
        </Reserved>
      </DataTable.Container>
      <Section path={props.path} title="Information">
        <List.Container>
          <InfoRow title="Name" />
          <InfoRow title="URL" />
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

const AppsTabsSkeleton = () => (
  <WithNav.Tabs>
    <For each={['My Apps', 'All Apps']}>
      {(label) => (
        <TabRound disabled>
          <div class="i-material-symbols:deployed-code-outline shrink-0 text-2xl/6" />
          {label}
        </TabRound>
      )}
    </For>
    <div class="ml-auto max-md:hidden">
      <AddNewAppButton />
    </div>
  </WithNav.Tabs>
)

const CreateAppSkeleton = () => (
  <div class="flex w-full flex-col items-center gap-10">
    <Progress.Container>
      <For each={steps}>
        {(step, i) => (
          <Progress.Step
            title={step.title}
            description={step.description}
            state={i() === 0 ? 'current' : 'incomplete'}
          />
        )}
      </For>
    </Progress.Container>
    <div class="bg-ui-primary flex w-full flex-col gap-6 rounded-lg p-6">
      <div class="border-ui-border h-12 w-full rounded-lg border" />
      <List.Container>
        <div class="h-16" />
        <RepositoryChoicesSkeleton />
      </List.Container>
    </div>
  </div>
)

/** What is below the header. */
export const PageSkeleton: Component<{ path: string }> = (props) => {
  const title = () =>
    ({
      '/builds': 'Build Queue',
      '/settings': 'Settings',
      '/apps/new': 'Create Application',
      '/repos/new': 'Register Repository',
    })[props.path]
  const isResource = () => /^\/(apps|repos)\/(?!new$)/.test(props.path)
  const isApp = () => props.path.startsWith('/apps/')
  return (
    <WithNav.Container>
      <WithNav.Navs>
        <Show
          when={isResource()}
          fallback={
            <Show when={props.path === '/apps'} fallback={<Nav title={title() ?? <BoneText class="w-60" />} />}>
              <AppsNav />
            </Show>
          }
        >
          <NavSkeleton app={isApp()} />
        </Show>
        <Switch>
          <Match when={props.path === '/apps'}>
            <AppsTabsSkeleton />
          </Match>
          <Match when={isResource() && isApp()}>
            <AppTabs id={idOf(props.path)} />
          </Match>
          <Match when={isResource()}>
            <RepositoryTabs id={idOf(props.path)} />
          </Match>
        </Switch>
      </WithNav.Navs>
      <WithNav.Body>
        <Show when={!isResource()} fallback={<TabSkeleton path={props.path} />}>
          <Show
            when={props.path === '/apps'}
            fallback={
              <MainViewContainer background={props.path === '/settings' ? 'white' : 'grey'}>
                <Show
                  when={props.path === '/settings'}
                  fallback={
                    <Switch fallback={<FormSkeleton fields={4} />}>
                      <Match when={props.path === '/builds'}>
                        <RowsSkeleton count={15} />
                      </Match>
                      <Match when={props.path === '/apps/new'}>
                        <CreateAppSkeleton />
                      </Match>
                    </Switch>
                  }
                >
                  <SshKeysSkeleton />
                </Show>
              </MainViewContainer>
            }
          >
            <div class="bg-ui-background h-full w-full px-[max(calc(50%-500px),32px)] pt-10 max-md:px-4">
              <div class="border-ui-border bg-ui-primary mb-8 h-12 w-full rounded-lg border" />
              <AppsSkeleton />
            </div>
          </Show>
        </Show>
      </WithNav.Body>
    </WithNav.Container>
  )
}

export const TokensSkeleton = () => (
  <DataTable.Container>
    <div class="flex w-full flex-wrap items-end justify-between gap-2">
      <DataTable.Titles>
        <DataTable.Title>MCP Tokens</DataTable.Title>
        <DataTable.SubTitle>MCPクライアントに、選択したアプリの読み取り権限を付与します。</DataTable.SubTitle>
      </DataTable.Titles>
      <Bone class="h-11 w-42 rounded-lg" />
    </div>
    <List.Container>
      <InfoRow class="h-14" />
    </List.Container>
  </DataTable.Container>
)

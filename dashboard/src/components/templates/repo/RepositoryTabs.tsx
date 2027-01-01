import type { Component } from 'solid-js'
import { WithNav } from '/@/components/layouts/WithNav'
import { TabIndicator, TabLink } from '/@/components/UI/TabRound'

export const RepositoryTabs: Component<{ id: string }> = (props) => (
  <WithNav.Tabs>
    <TabLink href={`/repos/${props.id}`} end>
      <div class="i-material-symbols:insert-chart-outline shrink-0 text-2xl/6" />
      Info
    </TabLink>
    <TabLink href={`/repos/${props.id}/settings`}>
      <div class="i-material-symbols:settings-outline shrink-0 text-2xl/6" />
      Settings
    </TabLink>
    <TabIndicator />
  </WithNav.Tabs>
)

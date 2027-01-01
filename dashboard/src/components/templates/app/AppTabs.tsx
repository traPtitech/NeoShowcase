import type { Component } from 'solid-js'
import { WithNav } from '/@/components/layouts/WithNav'
import { TabIndicator, TabLink } from '/@/components/UI/TabRound'

export const AppTabs: Component<{ id: string }> = (props) => (
  <WithNav.Tabs>
    <TabLink href={`/apps/${props.id}`} end>
      <div class="i-material-symbols:insert-chart-outline shrink-0 text-2xl/6" />
      Info
    </TabLink>
    <TabLink href={`/apps/${props.id}/builds`}>
      <div class="i-material-symbols:history shrink-0 text-2xl/6" />
      Build History
    </TabLink>
    <TabLink href={`/apps/${props.id}/settings`}>
      <div class="i-material-symbols:settings-outline shrink-0 text-2xl/6" />
      Settings
    </TabLink>
    <TabIndicator />
  </WithNav.Tabs>
)

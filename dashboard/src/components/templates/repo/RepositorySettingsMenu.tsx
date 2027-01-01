import type { Component } from 'solid-js'
import { SideLink, SideMenu } from '/@/components/UI/SideLink'

export const RepositorySettingsMenu: Component<{ id: string }> = (props) => {
  const base = () => `/repos/${props.id}/settings`
  return (
    <SideMenu>
      <SideLink href={base()} end icon={<div class="i-material-symbols:browse-activity-outline shrink-0 text-2xl/6" />}>
        General
      </SideLink>
      <SideLink
        href={`${base()}/authorization`}
        icon={<div class="i-material-symbols:conversion-path shrink-0 text-2xl/6" />}
      >
        Authorization
      </SideLink>
      <SideLink href={`${base()}/owners`} icon={<div class="i-material-symbols:person-outline shrink-0 text-2xl/6" />}>
        Owners
      </SideLink>
    </SideMenu>
  )
}

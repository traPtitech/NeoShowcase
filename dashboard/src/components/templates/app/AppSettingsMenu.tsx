import type { Component } from 'solid-js'
import { SideLink, SideMenu } from '/@/components/UI/SideLink'

export const AppSettingsMenu: Component<{ id: string }> = (props) => {
  const base = () => `/apps/${props.id}/settings`
  return (
    <SideMenu>
      <SideLink href={base()} end icon={<div class="i-material-symbols:browse-activity-outline shrink-0 text-2xl/6" />}>
        General
      </SideLink>
      <SideLink
        href={`${base()}/build`}
        icon={<div class="i-material-symbols:deployed-code-outline shrink-0 text-2xl/6" />}
      >
        Build
      </SideLink>
      <SideLink href={`${base()}/urls`} icon={<div class="i-material-symbols:language shrink-0 text-2xl/6" />}>
        URLs
      </SideLink>
      <SideLink
        href={`${base()}/portForwarding`}
        icon={<div class="i-material-symbols:lan-outline shrink-0 text-2xl/6" />}
      >
        Port Forwarding
      </SideLink>
      <SideLink href={`${base()}/envVars`} icon={<div class="i-material-symbols:password shrink-0 text-2xl/6" />}>
        Environment Variables
      </SideLink>
      <SideLink href={`${base()}/owners`} icon={<div class="i-material-symbols:person-outline shrink-0 text-2xl/6" />}>
        Owners
      </SideLink>
    </SideMenu>
  )
}

import { type RouteSectionProps, useLocation, useParams } from '@solidjs/router'
import { MainViewContainer } from '/@/components/layouts/MainView'
import { PageBoundary } from '/@/components/layouts/PageBoundary'
import { SideView } from '/@/components/layouts/SideView'
import SettingSkeleton from '/@/components/templates/SettingSkeleton'
import { SideLink, SideMenu } from '/@/components/UI/SideLink'
import { createOutlet } from '/@/libs/motion/outlet'

/** The panels in the order of the menu, after the one at its top. */
const panels = ['build', 'urls', 'portForwarding', 'envVars', 'owners']

export default (props: RouteSectionProps) => {
  const params = useParams()
  const base = () => `/apps/${params.id}/settings`
  const location = useLocation()
  const outlet = createOutlet(() => panels.indexOf(location.pathname.slice(base().length + 1)), 'y')

  return (
    <MainViewContainer>
      <SideView.Container>
        <SideView.Side>
          <SideMenu>
            <SideLink
              href={base()}
              end
              icon={<div class="i-material-symbols:browse-activity-outline shrink-0 text-2xl/6" />}
            >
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
            <SideLink
              href={`${base()}/owners`}
              icon={<div class="i-material-symbols:person-outline shrink-0 text-2xl/6" />}
            >
              Owners
            </SideLink>
          </SideMenu>
        </SideView.Side>
        <SideView.Main {...outlet()}>
          <PageBoundary fallback={<SettingSkeleton />}>{props.children}</PageBoundary>
        </SideView.Main>
      </SideView.Container>
    </MainViewContainer>
  )
}

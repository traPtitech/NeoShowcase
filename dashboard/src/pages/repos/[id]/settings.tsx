import { type RouteSectionProps, useLocation, useParams } from '@solidjs/router'
import { MainViewContainer } from '/@/components/layouts/MainView'
import { Measured } from '/@/components/layouts/Measured'
import { PageBoundary } from '/@/components/layouts/PageBoundary'
import { SideView } from '/@/components/layouts/SideView'
import { SlowNavigation } from '/@/components/layouts/SlowNavigation'
import { RepositorySettingsMenu } from '/@/components/templates/repo/RepositorySettingsMenu'
import { SettingsPanelSkeleton } from '/@/components/templates/Skeletons'

/** The settings a panel is of. */
const settingsOf = (path: string) => path.split('/', 4).join('/')

export default (props: RouteSectionProps) => {
  const params = useParams()
  const location = useLocation()

  return (
    <MainViewContainer>
      <SideView.Container>
        <SideView.Side>
          <RepositorySettingsMenu id={params.id ?? ''} />
        </SideView.Side>
        <SideView.Main>
          <PageBoundary skeleton={<SettingsPanelSkeleton path={location.pathname} />}>
            <SlowNavigation
              skeleton={(to, from) =>
                settingsOf(to) === settingsOf(from) ? <SettingsPanelSkeleton path={to} /> : undefined
              }
            >
              <Measured path={location.pathname} name="panel">
                {props.children}
              </Measured>
            </SlowNavigation>
          </PageBoundary>
        </SideView.Main>
      </SideView.Container>
    </MainViewContainer>
  )
}

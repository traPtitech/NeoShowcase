import { Title } from '@solidjs/meta'
import { useLocation } from '@solidjs/router'
import { Errored, type ParentComponent } from 'solid-js'
import ErrorView from '/@/components/layouts/ErrorView'
import { PageBoundary } from '/@/components/layouts/PageBoundary'
import { SlowNavigation } from '/@/components/layouts/SlowNavigation'
import { WithHeader } from '/@/components/layouts/WithHeader'
import { ConnectionNotice } from '/@/components/templates/ConnectionNotice'
import { PageSkeleton } from '/@/components/templates/Skeletons'
import { Toaster } from '/@/libs/toast'
import { Router } from '/@/router'

/** What a page shares with its neighbors: pages of the same key are tabs of one, which replaces them by itself. */
const pageKey = (path: string) => path.match(/^\/(apps|repos)\/(?!new$)[^/]+/)?.[0] ?? path

const Page: ParentComponent = (props) => {
  const location = useLocation()
  return (
    <PageBoundary skeleton={<PageSkeleton path={location.pathname} />}>
      <SlowNavigation skeleton={(to, from) => (pageKey(to) === pageKey(from) ? undefined : <PageSkeleton path={to} />)}>
        {props.children}
      </SlowNavigation>
    </PageBoundary>
  )
}

const App = () => (
  <>
    <Title>NeoShowcase</Title>
    <Toaster />
    <ConnectionNotice />
    {/* Last resort: only what the header and page boundaries cannot catch (the shell itself) ends up here. */}
    <Errored
      fallback={(error) => {
        console.error('[root]', error())
        return <ErrorView error={error()} />
      }}
    >
      <Router>
        {(props) => (
          <WithHeader>
            <Page>{props.children}</Page>
          </WithHeader>
        )}
      </Router>
    </Errored>
  </>
)

export default App

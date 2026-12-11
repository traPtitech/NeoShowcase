import { useLocation } from '@solidjs/router'
import type { ParentComponent } from 'solid-js'
import { createOutlet } from '/@/libs/motion/outlet'
import { Header } from '../templates/Header'
import { NavigationProgress } from '../templates/NavigationProgress'

/** From left to right: the lists in the order of the header, each followed by what it leads to. */
const pages = [/^\/apps$/, /^\/repos\//, /^\/apps\//, /^\/builds/, /^\/settings/]
const pagePosition = (pathname: string) => pages.findIndex((page) => page.test(pathname))

export const WithHeader: ParentComponent = (props) => {
  const location = useLocation()
  const outlet = createOutlet(() => pagePosition(location.pathname))

  return (
    <div class="grid h-full w-full grid-cols-1 grid-rows-[auto_1fr]">
      <NavigationProgress />
      <Header />
      <div {...outlet()} class="motion-outlet h-full w-full overflow-x-hidden overflow-y-auto">
        {props.children}
      </div>
    </div>
  )
}

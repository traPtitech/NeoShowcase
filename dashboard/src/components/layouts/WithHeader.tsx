import { useLocation } from '@solidjs/router'
import { createEffect, type ParentComponent } from 'solid-js'
import { Header } from '../templates/Header'
import { NavigationProgress } from '../templates/NavigationProgress'

export const WithHeader: ParentComponent = (props) => {
  const location = useLocation()
  let scroller!: HTMLDivElement
  createEffect(
    () => location.pathname,
    () => {
      scroller.scrollTop = 0
    },
  )
  return (
    <div class="grid h-full w-full grid-cols-1 grid-rows-[auto_1fr]">
      <NavigationProgress />
      <Header />
      {/* The place of the scrollbar is kept, so that a page that becomes longer than the screen does not move sideways */}
      <div ref={scroller} data-page-scroller class="h-full w-full scrollbar-gutter-stable overflow-y-auto">
        {props.children}
      </div>
    </div>
  )
}

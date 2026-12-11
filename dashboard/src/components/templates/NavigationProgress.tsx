import { useIsRouting } from '@solidjs/router'
import { type Component, Show } from 'solid-js'

/**
 * A bar at the top of the screen while a navigation waits for its page. The current page stays until the next one is
 * ready, so without it a click on a link looks like it did nothing. It fades in late enough not to flash when the page
 * is there in no time, and slows down the longer it takes.
 */
export const NavigationProgress: Component = () => {
  const isRouting = useIsRouting()
  return (
    <Show when={isRouting()}>
      <div
        role="progressbar"
        aria-label="ページを読み込み中"
        class="nav-progress bg-primary-main pointer-events-none fixed top-0 left-0 z-50 h-0.75 w-full"
      />
    </Show>
  )
}

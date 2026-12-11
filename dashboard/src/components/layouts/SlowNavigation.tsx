import { useIsRouting, useLocation } from '@solidjs/router'
import type { JSX } from '@solidjs/web'
import { createEffect, createMemo, createSignal, latest, type ParentComponent } from 'solid-js'

/** A page that is there by then simply takes the place of the last one. */
const skeletonAfterMs = 400

/**
 * Around the part of the page that a navigation replaces. The last page stays while the next one loads (with
 * `NavigationProgress`), but not for long: then the skeleton of the next one takes its place, so that one gets to where
 * one wanted to go, and does not operate what is about to go away.
 *
 * @param props.skeleton of the page at `to`. Nothing if this part stays, i.e. a part within it is replaced.
 */
export const SlowNavigation: ParentComponent<{
  skeleton: (to: string, from: string) => JSX.Element | undefined
}> = (props) => {
  const isRouting = useIsRouting()
  const location = useLocation()
  const target = createMemo(() => (isRouting() ? latest(() => location.pathname) : undefined))
  const [slow, setSlow] = createSignal<{ to: string; from: string }>()
  // Out of an effect, as anything on screen that reads the location would be held along with it
  let current = ''
  createEffect(
    () => location.pathname,
    (path) => {
      current = path
    },
  )
  createEffect(target, (to) => {
    if (to === undefined) {
      setSlow(undefined)
      return
    }
    const timer = setTimeout(() => setSlow({ to, from: current }), skeletonAfterMs)
    return () => clearTimeout(timer)
  })
  const skeleton = createMemo(() => {
    const paths = slow()
    return paths && props.skeleton(paths.to, paths.from)
  })

  return (
    <>
      <div class={skeleton() ? 'hidden' : 'contents'}>{props.children}</div>
      {skeleton()}
    </>
  )
}

import type { JSX } from '@solidjs/web'
import { createSignal, For, onSettled, Show } from 'solid-js'
import { Virtualizer } from 'virtua/solid'
import { pageScroller } from '/@/libs/pageScroller'

/**
 * A list of which only what is near the viewport is mounted.
 *
 * The virtualizer takes some frames to measure, and shows nothing until then. Meanwhile the first rows are in its place.
 */
export const VirtualList = <T,>(props: {
  data: T[]
  /** height of what is above the list */
  startMargin: number
  children: (item: T) => JSX.Element
}) => {
  const [isReady, setReady] = createSignal(false)
  let list!: HTMLDivElement
  onSettled(() => {
    let frame = 0
    const check = (framesLeft: number) => {
      const row = list.firstElementChild?.firstElementChild
      if (framesLeft === 0 || (row && getComputedStyle(row).visibility !== 'hidden')) setReady(true)
      else frame = requestAnimationFrame(() => check(framesLeft - 1))
    }
    frame = requestAnimationFrame(() => check(60))
    return () => cancelAnimationFrame(frame)
  })

  return (
    <div class="relative w-full">
      <Show when={!isReady()}>
        <div inert aria-hidden="true" class="absolute inset-x-0 top-0">
          <For each={props.data.slice(0, 6)}>{(item) => props.children(item)}</For>
        </div>
      </Show>
      <div ref={list}>
        <Virtualizer data={props.data} scrollRef={pageScroller()} startMargin={props.startMargin}>
          {(item) => props.children(item)}
        </Virtualizer>
      </div>
    </div>
  )
}

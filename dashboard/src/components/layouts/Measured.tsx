import { createEffect, type ParentComponent } from 'solid-js'

/**
 * The height of what a skeleton stands for depends on the data (how many rows?), so it is remembered from the last
 * visit: wrap the content in `<Measured>`, and its skeleton in `<Reserved>` of the same path and name.
 */

const storageKey = 'block-heights'
const maxEntries = 300

let heights: Map<string, number> | undefined
const load = () => {
  if (heights) return heights
  try {
    heights = new Map(JSON.parse(localStorage.getItem(storageKey) ?? '[]') as [string, number][])
  } catch {
    heights = new Map() // broken or unavailable storage
  }
  return heights
}

let saving: ReturnType<typeof setTimeout> | undefined
const remember = (key: string, height: number) => {
  const all = load()
  if (all.get(key) === height) return
  all.delete(key)
  all.set(key, height)
  if (all.size > maxEntries) all.delete([...all.keys()][0])
  clearTimeout(saving)
  saving = setTimeout(() => {
    try {
      localStorage.setItem(storageKey, JSON.stringify([...all]))
    } catch {
      // ignore
    }
  }, 500)
}

/** Texts wrap differently in windows of another width. */
const keyOf = (path: string, name: string) => `${window.innerWidth} ${path} ${name}`

type Props = {
  /** of the page */
  path: string
  name: string
}

export const Measured: ParentComponent<Props> = (props) => {
  let block!: HTMLDivElement
  createEffect(
    () => [props.path, props.name] as const,
    ([path, name]) => {
      if (typeof ResizeObserver === 'undefined') return
      let timer: ReturnType<typeof setTimeout> | undefined
      const measure = () => {
        clearTimeout(timer)
        if (block.querySelector('.bone, .bone-text')) timer = setTimeout(measure, 500)
        else if (block.offsetHeight > 0) remember(keyOf(path, name), block.offsetHeight)
      }
      const observer = new ResizeObserver(measure)
      observer.observe(block)
      return () => {
        clearTimeout(timer)
        observer.disconnect()
      }
    },
  )
  return (
    <div ref={block} class="w-full">
      {props.children}
    </div>
  )
}

export const Reserved: ParentComponent<Props> = (props) => {
  const height = () => load().get(keyOf(props.path, props.name))
  return (
    <div class="w-full" style={height() === undefined ? undefined : { height: `${height()}px`, overflow: 'clip' }}>
      {props.children}
    </div>
  )
}

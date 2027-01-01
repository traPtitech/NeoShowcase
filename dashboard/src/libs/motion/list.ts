import { canAnimate, leave, prefersReducedMotion } from './leave'

type Box = { x: number; y: number; width: number; height: number }

const timing: KeyframeAnimationOptions = { duration: 300, easing: 'cubic-bezier(0.22, 1, 0.36, 1)' }

/** More rows than this coming or going is not somebody adding or removing one (but a search, or other data). */
const maxChanges = 2

/**
 * `ref` for an element that rows are added to and removed from by the user: the new row appears, the removed one fades
 * out, and the others move to their new place instead of jumping. Not for lists that change on their own (polling).
 *
 * - `anchor: 'bottom'`: the list grows upwards, as it is fixed to the bottom of the screen.
 * - `resize`: what is below the list moves along, too.
 */
export const animateList =
  (options: { anchor?: 'top' | 'bottom'; resize?: boolean } = {}) =>
  (list: HTMLElement) => {
    if (!canAnimate(list)) return

    let boxes = new Map<HTMLElement, Box>()
    let height = 0
    let resizing: Animation | undefined

    const children = () => [...list.children].filter((el) => el instanceof HTMLElement)
    /** Where the rows are laid out in the list. Unlike their rects, this does not include animations. */
    const measure = () => {
      const bottom = options.anchor === 'bottom' ? list.offsetHeight : 0
      return new Map(
        children().map((el) => {
          const inList = el.offsetParent === list
          const x = el.offsetLeft - (inList ? 0 : list.offsetLeft)
          const y = el.offsetTop - (inList ? 0 : list.offsetTop) - bottom
          return [el, { x, y, width: el.offsetWidth, height: el.offsetHeight }]
        }),
      )
    }
    const remember = () => {
      boxes = measure()
      if (resizing?.playState !== 'running') height = list.offsetHeight
    }

    const onChange = () => {
      const before = boxes
      const isResizing = resizing?.playState === 'running'
      const heightBefore = isResizing ? list.getBoundingClientRect().height : height
      resizing?.cancel()
      remember()

      // the first rows, e.g. of a form that has just been filled, or that was kept out of the document while loading
      if (options.resize && heightBefore === 0) return

      const added = [...boxes.keys()].filter((el) => !before.has(el))
      const removed = [...before].filter(([el]) => !boxes.has(el))
      if (added.length + removed.length === 0 || Math.max(added.length, removed.length) > maxChanges) return

      const origin = list.getBoundingClientRect()
      const originY = options.anchor === 'bottom' ? origin.bottom : origin.top - list.scrollTop
      for (const [el, box] of removed) {
        const top = originY + box.y
        const isVisible = options.anchor === 'bottom' || (top >= origin.top && top < origin.top + heightBefore)
        if (isVisible) leave(el, { ...box, left: origin.left + box.x, top })
      }
      for (const el of added) el.animate({ opacity: [0, 1] }, timing)

      if (prefersReducedMotion()) return
      for (const [el, to] of boxes) {
        const from = before.get(el)
        if (!from) continue
        const now = currentTranslate(el) // where a move that is still going on has got to
        const x = from.x - to.x + now.x
        const y = from.y - to.y + now.y
        if (x !== 0 || y !== 0) el.animate({ translate: [`${x}px ${y}px`, '0px 0px'] }, timing)
      }
      if (options.resize && heightBefore !== height) {
        const heights = [`${heightBefore}px`, `${height}px`]
        resizing = list.animate({ height: heights, overflow: ['clip', 'clip'] }, timing)
      }
    }

    // from the next frame on: the first rows are just there
    requestAnimationFrame(() => {
      remember()
      new MutationObserver(onChange).observe(list, { childList: true })
      new ResizeObserver(remember).observe(list)
    })
  }

const currentTranslate = (el: HTMLElement) => {
  const [x = 0, y = 0] = getComputedStyle(el)
    .translate.split(' ')
    .map((v) => Number.parseFloat(v) || 0)
  return { x, y }
}

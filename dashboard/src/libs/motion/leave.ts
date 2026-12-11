/**
 * Fading out what was removed from the document. What is left to be seen is a lifeless copy: the original is gone at
 * once, so it never gets in the way of the next click (and whoever removed it need not know about animations).
 *
 * How it leaves is up to `[data-leaving]` in animate.css.
 */
export const leave = (removed: HTMLElement, box?: { left: number; top: number; width: number; height: number }) => {
  if (!canAnimate(removed)) return
  const copy = removed.cloneNode(true) as HTMLElement
  for (const el of [copy, ...copy.querySelectorAll('[id], [name]')]) {
    el.removeAttribute('id')
    el.removeAttribute('name') // a radio button would uncheck the others of that name
  }
  copy.inert = true
  copy.ariaHidden = 'true'
  copy.dataset.leaving = ''
  if (box) {
    Object.assign(copy.style, {
      position: 'fixed',
      zIndex: '100',
      margin: '0',
      left: `${box.left}px`,
      top: `${box.top}px`,
      width: `${box.width}px`,
      height: `${box.height}px`,
    })
  }
  document.body.append(copy)
  copyScroll(removed, copy)
  Promise.allSettled(copy.getAnimations().map((a) => a.finished)).then(() => copy.remove())
}

/** jsdom has no Web Animations. */
export const canAnimate = (el: Element) => typeof el.animate === 'function'

export const prefersReducedMotion = () => window.matchMedia('(prefers-reduced-motion: reduce)').matches

// An element loses its scroll position when it is removed, so it has to be known beforehand.
const lastScroll = new WeakMap<Element, ScrollToOptions>()

const copyScroll = (from: Element, to: Element) => {
  const copies = to.querySelectorAll('*')
  from.querySelectorAll('*').forEach((el, i) => {
    const scroll = lastScroll.get(el)
    if (scroll) copies[i].scrollTo(scroll)
  })
}

/** Fades out the layers on top of the page (dialogs, menus, tooltips): what Kobalte portals into `<body>`. */
export const fadeOutClosedLayers = () => {
  document.addEventListener(
    'scroll',
    ({ target }) => {
      if (target instanceof Element) lastScroll.set(target, { left: target.scrollLeft, top: target.scrollTop })
    },
    { capture: true, passive: true },
  )
  new MutationObserver((records) => {
    for (const node of records.flatMap((r) => [...r.removedNodes])) {
      if (node instanceof HTMLElement && !node.isConnected && node.dataset.leaving === undefined) leave(node)
    }
  }).observe(document.body, { childList: true })
}

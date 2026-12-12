import type { Page } from '@playwright/test'

/**
 * What sticks out of the box it is in, on the left or the right, such as `"2 days ago" sticks out of <div class="...">`.
 *
 * May be cut off or scrolled: what ends in an ellipsis, text in inputs, logs (`code`), and strips of tabs
 * (`scrollbar-hidden`). May stick out: what is positioned absolutely.
 */
export const overflowing = (page: Page): Promise<string[]> =>
  page.evaluate(() => {
    const found = new Set<string>()
    const tag = (el: Element) => `<${el.localName} class="${el.getAttribute('class') ?? ''}">`

    const check = (what: string, rect: DOMRect, from: Element | null) => {
      if (rect.width < 2 || rect.height < 2) return
      for (let box = from; box && box !== document.body; box = box.parentElement) {
        const { display, textOverflow, position } = getComputedStyle(box)
        if (textOverflow === 'ellipsis' || box.matches('code, textarea, .scrollbar-hidden')) return
        const outer = box.getBoundingClientRect()
        if (outer.width < 2) return // visually hidden, such as the native input of a select
        const boxed = display !== 'inline' && display !== 'contents'
        if (boxed && (rect.right > outer.right + 1 || rect.left < outer.left - 1)) {
          found.add(`${what} sticks out of ${tag(box)}`)
          return
        }
        if (position === 'absolute' || position === 'fixed') return
      }
    }

    const texts = document.createTreeWalker(document.body, NodeFilter.SHOW_TEXT)
    while (texts.nextNode()) {
      const text = texts.currentNode
      const parent = text.parentElement
      const content = text.textContent?.trim()
      if (!content || !parent?.checkVisibility({ visibilityProperty: true })) continue
      const range = document.createRange()
      range.selectNodeContents(text)
      for (const rect of range.getClientRects()) check(`"${content.slice(0, 40)}"`, rect, parent)
    }
    for (const el of document.querySelectorAll('button, input, img, svg, [class*="i-material-symbols"]')) {
      if (!el.checkVisibility({ visibilityProperty: true })) continue
      if (getComputedStyle(el).position === 'absolute') continue
      check(tag(el), el.getBoundingClientRect(), el.parentElement)
    }

    if (document.documentElement.scrollWidth > window.innerWidth) found.add('the page is wider than the screen')
    return [...found]
  })

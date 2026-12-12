import { useLinkState } from '@solidjs/router'
import type { Component } from 'solid-js'

/**
 * The mark of the selected one among several items, e.g. tabs. It slides from one to the next. Goes into an element
 * with the class `indicator-group`, next to the items, of which the selected one has `data-indicated`.
 *
 * Browsers without CSS anchor positioning do not show it: an item must still look selected by itself.
 */
export const Indicator: Component<{ class?: string }> = (props) => (
  <div aria-hidden="true" class={['indicator', props.class]} />
)

/** For a link as an item. Already while its page is loading. */
export const useIndicatedLink = (href: () => string, options?: { end?: boolean }) => {
  const link = useLinkState(href, options)
  return {
    selected: () => link.active() || link.pending(),
    indicated: () => (link.pending() ? 'pending' : link.active() ? 'active' : undefined),
  }
}

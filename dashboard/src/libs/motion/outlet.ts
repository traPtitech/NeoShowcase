import type { JSX } from '@solidjs/web'
import { type Accessor, createMemo } from 'solid-js'

type Outlet = Pick<JSX.HTMLAttributes<HTMLElement>, 'class' | 'style'> & { 'data-enter': '' | undefined }

/**
 * For the element whose children are replaced when the user goes from one page (tab, step) to another:
 * `<div {...outlet()}>`. The new one comes in from the side it is on, as given by `position`: the place of the page in
 * the order it has on screen. Nothing moves when the first page is shown, or while `position` stays the same.
 *
 * @param axis 'x' for tabs in a row, 'y' for a menu in a column.
 */
export const createOutlet = (position: Accessor<number>, axis: 'x' | 'y' = 'x'): Accessor<Outlet> => {
  const move = createMemo<{ to: number; direction: number }>((prev) => {
    const to = position()
    if (!prev) return { to, direction: 0 }
    return to === prev.to ? prev : { to, direction: Math.sign(to - prev.to) }
  })
  return () => ({
    class: 'motion-outlet',
    'data-enter': move().direction === 0 ? undefined : '',
    style: { [`--enter-${axis}`]: move().direction },
  })
}

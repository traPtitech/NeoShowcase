import type { JSX } from '@solidjs/web'
import type { ParentComponent } from 'solid-js'
import { Indicator, useIndicatedLink } from './Indicator'

/** Side menu entry of settings layouts, styled like `<Button variants="text" full>`, rendered as an anchor. */
export const SideLink = (props: { href: string; end?: boolean; icon: JSX.Element; children: JSX.Element }) => {
  const link = useIndicatedLink(() => props.href, { end: props.end })
  return (
    <a
      href={props.href}
      data-indicated={link.indicated()}
      class={[
        'motion-tint hover:bg-transparency-primary-hover flex h-11 w-full cursor-pointer items-center gap-1 rounded-lg px-4',
        link.selected() ? 'bg-transparency-primary-selected text-primary-main' : 'text-text-black bg-inherit',
      ]}
    >
      <div class="size-6 leading-4">{props.icon}</div>
      <div class="text-bold whitespace-nowrap">{props.children}</div>
    </a>
  )
}

/** The side menu: a column of `SideLink`s. */
export const SideMenu: ParentComponent = (props) => (
  <div class="indicator-group !sticky top-0 flex w-full flex-col">
    {props.children}
    <Indicator class="bg-transparency-primary-selected rounded-lg" />
  </div>
)

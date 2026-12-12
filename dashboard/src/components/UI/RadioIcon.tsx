import type { Component } from 'solid-js'

export interface Props {
  selected: boolean
  disabled?: boolean
}

export const RadioIcon: Component<Props> = (props) => {
  return (
    <div
      class={[
        'motion-tint grid size-5 place-items-center rounded-full border-2',
        props.selected ? 'border-primary-main bg-primary-main' : 'border-ui-tertiary bg-ui-background',
        { '!border-text-disabled !bg-text-disabled cursor-not-allowed': props.disabled },
      ]}
    >
      <div class="motion-mark bg-ui-primary size-2 rounded-full" data-shown={props.selected ? '' : undefined} />
    </div>
  )
}

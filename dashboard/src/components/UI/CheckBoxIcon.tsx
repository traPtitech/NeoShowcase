import type { Component } from 'solid-js'

export interface Props {
  checked: boolean
  disabled?: boolean
}

export const CheckBoxIcon: Component<Props> = (props) => {
  return (
    <div
      class={[
        'motion-tint text-ui-primary flex aspect-square h-auto w-full items-center justify-center rounded border-2',
        props.checked ? 'border-primary-main bg-primary-main' : 'border-ui-tertiary bg-ui-background',
        { '!border-text-disabled !bg-text-disabled cursor-not-allowed': props.disabled },
      ]}
    >
      <div
        class="motion-mark i-material-symbols:check shrink-0 text-xl/5"
        data-shown={props.checked ? '' : undefined}
      />
    </div>
  )
}

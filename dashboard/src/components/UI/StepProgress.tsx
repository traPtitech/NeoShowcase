import type { Component } from 'solid-js'
import { styled } from '/@/components/styled-components'

const Container = styled('div', 'flex w-full gap-4 max-md:gap-2')

const StepProgress: Component<{
  title: string
  description: string
  state: 'complete' | 'current' | 'incomplete'
}> = (props) => {
  return (
    <div class="flex w-full min-w-0 flex-col gap-2">
      <div class="bg-ui-tertiary h-1 w-full overflow-hidden rounded-sm">
        <div
          class={[
            'bg-primary-main h-full w-full origin-left transition-transform duration-[--motion-slow] ease-[--motion-ease]',
            { 'scale-x-0': props.state === 'incomplete' },
          ]}
        />
      </div>
      <div
        class={[
          'motion-tint flex w-full flex-col rounded px-3 pt-1.5 pb-2 max-md:px-1',
          {
            complete: 'text-primary-main',
            current: 'bg-transparency-primary-hover text-primary-main',
            incomplete: 'text-text-grey',
          }[props.state],
        ]}
      >
        <div class="h3-bold flex items-center gap-1.5 max-md:text-base">{props.title}</div>
        <div class="caption-regular">{props.description}</div>
      </div>
    </div>
  )
}

export const Progress = {
  Container,
  Step: StepProgress,
}

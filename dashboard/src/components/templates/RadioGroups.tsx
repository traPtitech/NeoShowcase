import { RadioGroup as KRadioGroup } from '@kobalte/core/radio-group'
import type { JSX } from '@solidjs/web'
import { For, omit, Show } from 'solid-js'
import { RadioIcon } from '../UI/RadioIcon'
import { ToolTip, type TooltipProps } from '../UI/ToolTip'
import { TooltipInfoIcon } from '../UI/TooltipInfoIcon'
import { RequiredMark, TitleContainer } from './FormItem'

export interface RadioOption<T extends string> {
  value: T
  label: string
  description?: string
}

export interface Props<T extends string> {
  name?: string
  error?: string
  label?: string
  options: RadioOption<T>[]
  value?: T
  setValue?: (value: T) => void
  wrap?: boolean
  full?: boolean
  required?: boolean
  disabled?: boolean
  readOnly?: boolean
  info?: TooltipProps
  tooltip?: TooltipProps
  ref?: (element: HTMLInputElement | HTMLTextAreaElement) => void
  onInput?: JSX.EventHandler<HTMLInputElement | HTMLTextAreaElement, InputEvent>
  onChange?: JSX.EventHandler<HTMLInputElement | HTMLTextAreaElement, Event>
  onBlur?: JSX.EventHandler<HTMLInputElement | HTMLTextAreaElement, FocusEvent>
}

export const RadioGroup = <T extends string>(props: Props<T>): JSX.Element => {
  const inputProps = omit(
    props,
    'name',
    'value',
    'options',
    'required',
    'disabled',
    'readOnly',
    'wrap',
    'full',
    'info',
    'tooltip',
    'setValue',
    'error',
    'label',
  )

  return (
    <KRadioGroup
      class="flex w-full flex-col gap-2"
      name={props.name}
      value={props.value}
      required={props.required}
      disabled={props.disabled}
      readOnly={props.readOnly}
      validationState={props.error ? 'invalid' : 'valid'}
      onChange={(v) => props.setValue?.(v as T)}
      orientation="horizontal"
    >
      <Show when={props.label}>
        <TitleContainer>
          <KRadioGroup.Label class="text-bold text-text-black whitespace-nowrap">{props.label}</KRadioGroup.Label>
          <Show when={props.required}>
            <RequiredMark>*</RequiredMark>
          </Show>
          <Show when={props.info}>
            <TooltipInfoIcon {...props.info} />
          </Show>
        </TitleContainer>
      </Show>
      <ToolTip {...props.tooltip} class="w-full">
        <div class={['flex w-full gap-4', props.wrap ? 'flex-wrap' : 'flex-nowrap max-md:flex-col']}>
          <For each={props.options}>
            {(option) => (
              <KRadioGroup.Item
                value={option.value}
                class={[
                  'min-w-[min(200px,100%)]',
                  'focus-within:outline-primary-main rounded-lg focus-within:outline focus-within:outline-3',
                  props.full ? 'w-full' : 'w-fit',
                ]}
              >
                <KRadioGroup.ItemInput {...inputProps} />
                <KRadioGroup.ItemLabel
                  class={[
                    'motion-tint border-ui-border bg-ui-primary text-regular text-text-black flex h-full w-full cursor-pointer flex-col gap-2 rounded-lg border p-4',
                    'hover:[&:not([data-disabled]):not([data-readonly])]:bg-color-overlay-ui-primary-to-transparency-primary-hover',
                    'data-[readonly]:cursor-not-allowed',
                    'data-[checked]:outline-primary-main data-[checked]:outline data-[checked]:outline-2',
                    'data-[disabled]:bg-ui-tertiary data-[disabled]:text-text-disabled data-[disabled]:cursor-not-allowed',
                    'data-[invalid]:outline-accent-error data-[invalid]:outline data-[invalid]:outline-2',
                    'min-w-[min(200px,100%)]',
                    props.full ? 'w-full' : 'w-fit',
                  ]}
                >
                  <div class="text-regular text-text-black grid grid-cols-[1fr_20px] items-center justify-start gap-2">
                    {option.label}
                    <KRadioGroup.ItemControl>
                      <KRadioGroup.ItemIndicator forceMount>
                        <RadioIcon selected={option.value === props.value} />
                      </KRadioGroup.ItemIndicator>
                    </KRadioGroup.ItemControl>
                  </div>
                  <Show when={option.description}>
                    <div class="caption-regular text-text-black">{option.description}</div>
                  </Show>
                </KRadioGroup.ItemLabel>
              </KRadioGroup.Item>
            )}
          </For>
        </div>
      </ToolTip>
      <KRadioGroup.ErrorMessage class="motion-reveal text-accent-error text-regular w-full">
        {props.error}
      </KRadioGroup.ErrorMessage>
    </KRadioGroup>
  )
}

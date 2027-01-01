import { type Component, Show } from 'solid-js'
import { CopyButton } from './CopyButton'
import { ToolTip } from './ToolTip'

const Code: Component<{
  value: string
  copyable?: boolean
}> = (props) => {
  return (
    <div
      class={[
        'bg-ui-secondary text-regular text-text-black relative mt-1 w-full min-w-[calc(1lh+8px)] overflow-x-auto rounded px-2 py-1 !font-[Menlo,Monaco,Consolas,Courier_New,monospace] whitespace-pre-wrap',
        { 'pr-10': props.copyable },
      ]}
    >
      {props.value}
      <Show when={props.copyable}>
        <ToolTip content="copy to clipboard">
          <CopyButton
            value={props.value}
            class="border-ui-border text-text-black hover:bg-black-alpha-200 active:bg-black-alpha-300 absolute top-1 right-2 size-6 cursor-pointer place-content-center rounded border bg-inherit leading-4"
            iconClass="text-xl/5"
          />
        </ToolTip>
      </Show>
    </div>
  )
}

export default Code

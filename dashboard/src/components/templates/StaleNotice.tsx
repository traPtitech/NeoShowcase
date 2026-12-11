import { type Component, Show } from 'solid-js'

/** Says that the data on screen may be out of date, because the last attempt to refetch it has failed. */
export const StaleNotice: Component<{ stale: boolean }> = (props) => (
  <Show when={props.stale}>
    <div role="status" class="text-regular text-text-grey mx-auto flex w-full max-w-250 items-center gap-1 px-8 pb-4">
      <div class="i-material-symbols:cloud-off-outline text-accent-warn shrink-0 text-xl/5" />
      最新の情報を取得できません。古い内容を表示しています。
    </div>
  </Show>
)

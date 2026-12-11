import { type Component, Show } from 'solid-js'
import { Button } from '../UI/Button'

/** Says that the data on screen may be out of date, because the last attempt to refetch it has failed. */
export const StaleNotice: Component<{ stale: boolean; onRetry: () => void }> = (props) => (
  <Show when={props.stale}>
    <div role="status" class="text-regular text-text-grey flex w-full flex-wrap items-center gap-1">
      <div class="i-material-symbols:cloud-off-outline text-accent-warn shrink-0 text-xl/5" />
      最新の情報を取得できません。古い内容を表示しています。
      <Button variants="ghost" size="small" onClick={() => props.onRetry()}>
        再読み込み
      </Button>
    </div>
  </Show>
)

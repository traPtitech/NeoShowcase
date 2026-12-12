import { type Component, createSignal } from 'solid-js'
import { writeToClipboard } from '/@/libs/clipboard'

/** Copies `value`, and shows a check mark in place of its icon for a moment. */
export const CopyButton: Component<{ value: string; class: string; iconClass: string }> = (props) => {
  const [copied, setCopied] = createSignal(false)
  let timer: ReturnType<typeof setTimeout> | undefined

  const copy = async () => {
    try {
      await writeToClipboard(props.value)
    } catch {
      return // reported by writeToClipboard
    }
    setCopied(true)
    clearTimeout(timer)
    timer = setTimeout(() => setCopied(false), 1500)
  }

  const icon = (shown: boolean, name: string) => (
    <div
      class={['motion-mark col-start-1 row-start-1 shrink-0', name, props.iconClass]}
      data-shown={shown ? '' : undefined}
    />
  )

  return (
    <button class={['motion-press grid', props.class]} onClick={copy} aria-label="コピー" type="button">
      {icon(!copied(), 'i-material-symbols:content-copy-outline')}
      {icon(copied(), 'i-material-symbols:check text-accent-success')}
    </button>
  )
}

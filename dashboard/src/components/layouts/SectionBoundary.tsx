import { useLocation } from '@solidjs/router'
import type { JSX } from '@solidjs/web'
import { type Component, Errored, Loading, type ParentComponent, Show, untrack } from 'solid-js'
import { isTransient } from '/@/libs/recovery'
import { retryAll } from '/@/libs/session'
import { Button } from '../UI/Button'
import { DataTable } from './DataTable'
import { Measured, Reserved } from './Measured'
import { Recovering } from './PageBoundary'

type ErrorViewProps = {
  title: string
  error: unknown
  onRetry: () => void
}

const errorMessage = (error: unknown) => (error instanceof Error ? error.message : undefined)

const SectionErrorView: Component<ErrorViewProps> = (props) => (
  <DataTable.Container>
    <DataTable.Title>{props.title}</DataTable.Title>
    <div class="border-ui-border bg-ui-primary flex w-full items-center gap-4 rounded-lg border px-5 py-4">
      <div class="i-material-symbols:error text-accent-error shrink-0 text-2xl/6" />
      <div class="flex w-full flex-col overflow-x-hidden">
        <span class="h4-medium text-accent-error">Failed to load</span>
        <Show when={errorMessage(props.error)}>
          {(message) => <span class="overflow-wrap-anywhere text-regular text-text-grey">{message()}</span>}
        </Show>
      </div>
      <Button
        onClick={props.onRetry}
        size="medium"
        variants="border"
        leftIcon={<div class="i-material-symbols:refresh shrink-0 text-2xl/6" />}
      >
        Retry
      </Button>
    </div>
  </DataTable.Container>
)

const CompactErrorView: Component<ErrorViewProps> = (props) => (
  <Button
    onClick={props.onRetry}
    size="medium"
    variants="text"
    leftIcon={<div class="i-material-symbols:error text-accent-error shrink-0 text-2xl/6" />}
    tooltip={{
      style: 'left',
      content: (
        <>
          <div>Failed to load {props.title}</div>
          <Show when={errorMessage(props.error)}>{(message) => <div>{message()}</div>}</Show>
        </>
      ),
    }}
  >
    Retry
  </Button>
)

/**
 * SectionBoundary confines the failure of one independently fetched piece of data to the block that shows it,
 * leaving sibling blocks rendered. While the block is loading for the first time it shows `skeleton`, with the heading
 * already in place.
 *
 * If the server cannot be reached, the skeleton stays until a retry in the background brings the data
 * (`/@/libs/recovery`). On other failures the block is replaced with its heading, the message and a Retry button. It
 * goes through `retryAll`, so placing a boundary never involves naming the resources beneath it.
 */
export const SectionBoundary: ParentComponent<{
  /** Name of the data this boundary reads. The 'section' variant renders it as the section heading. */
  title: string
  /** As high as the block, so that nothing moves when it is there. */
  skeleton: JSX.Element
  /**
   * How the boundary presents itself. 'section' (the default) owns a heading and a full-width body.
   * 'compact' fits a slot the size of a single control, such as the header, and moves the detail into a tooltip.
   */
  variant?: 'section' | 'compact'
  /**
   * 'section' only: the children (and the skeleton) render their own heading (e.g. one with actions that depend on the
   * data), so the boundary adds none while healthy. The failure view still shows `title`.
   */
  bare?: boolean
}> = (props) => {
  const location = useLocation()
  const skeleton = () => (
    <Show when={props.variant !== 'compact'} fallback={props.skeleton}>
      <Reserved path={location.pathname} name={props.title}>
        {props.skeleton}
      </Reserved>
    </Show>
  )
  const Frame: ParentComponent = (frame) => (
    <Show when={props.variant !== 'compact' && !props.bare} fallback={frame.children}>
      <DataTable.Container>
        <DataTable.Title>{props.title}</DataTable.Title>
        {frame.children}
      </DataTable.Container>
    </Show>
  )
  const Failed: Component<{ error: unknown; reset: () => void }> = (failed) => {
    untrack(() => console.error(`[section: ${props.title}]`, failed.error))
    const onRetry = async () => {
      await retryAll()
      failed.reset()
    }
    return props.variant === 'compact' ? (
      <CompactErrorView title={props.title} error={failed.error} onRetry={onRetry} />
    ) : (
      <SectionErrorView title={props.title} error={failed.error} onRetry={onRetry} />
    )
  }

  return (
    <Errored
      fallback={(err, reset) => (
        <Show when={isTransient(err())} fallback={<Failed error={err()} reset={reset} />}>
          <Recovering error={err()} reset={reset}>
            <Frame>{skeleton()}</Frame>
          </Recovering>
        </Show>
      )}
    >
      <Frame>
        <Loading fallback={skeleton()}>
          <Show when={props.variant !== 'compact'} fallback={props.children}>
            <Measured path={location.pathname} name={props.title}>
              {props.children}
            </Measured>
          </Show>
        </Loading>
      </Frame>
    </Errored>
  )
}

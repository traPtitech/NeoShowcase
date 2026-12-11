import type { JSX } from '@solidjs/web'
import { type Component, Errored, Loading, onSettled, type ParentComponent, Show, untrack } from 'solid-js'
import { isTransient, reportProblem } from '/@/libs/recovery'
import { retryAll } from '/@/libs/session'
import ErrorView from './ErrorView'

/** Stands in for what could not be loaded, and has it retried in the background (`/@/libs/recovery`). */
export const Recovering: ParentComponent<{ error: unknown; reset: () => void }> = (props) => {
  onSettled(() => reportProblem({ kind: 'missing', error: props.error, retry: props.reset }))
  return <div class="bones-still contents">{props.children}</div>
}

const PageError: Component<{ error: unknown; reset: () => void }> = (props) => {
  untrack(() => console.error('[page]', props.error))
  return (
    <ErrorView
      error={props.error}
      reset={async () => {
        await retryAll()
        props.reset()
      }}
    />
  )
}

/**
 * PageBoundary catches the failure of a page's main data, and of any part of the page without its own
 * SectionBoundary, and holds the page's skeleton. The header and the navigation around the page stay rendered.
 *
 * If the server cannot be reached, the skeleton stays until a retry in the background brings the data. Other errors are
 * shown, with a Retry button that re-asks the data layer (`retryAll`) before resetting.
 */
export const PageBoundary: ParentComponent<{ skeleton: JSX.Element }> = (props) => (
  <Errored
    fallback={(err, reset) => (
      <Show when={isTransient(err())} fallback={<PageError error={err()} reset={reset} />}>
        <Recovering error={err()} reset={reset}>
          {props.skeleton}
        </Recovering>
      </Show>
    )}
  >
    <Loading fallback={props.skeleton}>{props.children}</Loading>
  </Errored>
)

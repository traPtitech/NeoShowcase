import { type Accessor, action, createMemo, createOptimistic } from 'solid-js'
import { handleAPIError } from '/@/libs/api'

export type Mutation<Args extends unknown[]> = {
  /** Runs the mutation. Does nothing while it is already running. */
  run: (...args: Args) => Promise<void>
  /** True until the data it changed is back on screen. Show it on the control that runs it (`<Button loading>`). */
  pending: Accessor<boolean>
}

/**
 * A request that changes data on the server, started by a click.
 *
 * `request` should end by awaiting the refetch of what it changed, so that `pending` covers it and the control does
 * not offer the old choice again in between. A failure is reported as a toast with the message `failure`.
 *
 * Settings forms do not need this: Formisch's `form.isSubmitting` already does the same.
 */
export const createMutation = <Args extends unknown[]>(
  request: (...args: Args) => Promise<void>,
  failure: string | ((...args: Args) => string),
  /** The id of what is changed, where a page is reused for the next one: that one is not busy with this one. */
  key?: Accessor<unknown>,
): Mutation<Args> => {
  const currentKey = createMemo(() => key?.())
  const state = createMemo(() => {
    currentKey()
    return createRun(request)
  })

  const run = async (...args: Args) => {
    const current = state()
    if (current.running) return
    current.running = true
    // before the request, as what it describes may be changed by the refetch
    const message = typeof failure === 'string' ? failure : failure(...args)
    try {
      await current.start(...args)
    } catch (e) {
      handleAPIError(e, message)
    } finally {
      current.running = false
    }
  }
  return { run, pending: () => state().pending() }
}

const createRun = <Args extends unknown[]>(request: (...args: Args) => Promise<void>) => {
  const [pending, setPending] = createOptimistic(false)
  // The transaction holds only `pending`: after its first `await`, `request` runs outside of it. A refetch inside would
  // not show until the action ends, and would hold whatever the user does meanwhile.
  const start = action(function* (...args: Args) {
    setPending(true)
    yield request(...args)
  })

  // `running` next to `pending`: that is written on the next flush, too late for the second click of a double click
  return { start, pending, running: false }
}

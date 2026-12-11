import { type Accessor, action, createOptimistic } from 'solid-js'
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
): Mutation<Args> => {
  const [pending, setPending] = createOptimistic(false)
  // `pending` is written on the next flush, which is too late for the second click of a double click
  let running = false

  // The transaction holds only `pending`: after its first `await`, `request` runs outside of it. A refetch inside would
  // not show until the action ends, and would hold whatever the user does meanwhile.
  const start = action(function* (...args: Args) {
    setPending(true)
    yield request(...args)
  })

  const run = async (...args: Args) => {
    if (running) return
    running = true
    // before the request, as what it describes may be changed by the refetch
    const message = typeof failure === 'string' ? failure : failure(...args)
    try {
      await start(...args)
    } catch (e) {
      handleAPIError(e, message)
    } finally {
      running = false
    }
  }
  return { run, pending }
}

import { Code, ConnectError } from '@connectrpc/connect'
import { type Accessor, createDeferred, createMemo, refresh, untrack } from 'solid-js'

export type Deferred<T> = Accessor<T> & {
  /** Fetches again, with the current value on screen meanwhile. */
  refetch: () => void
}

/**
 * Data whose refetch holds nothing: the last answer stays on screen until the next one is there, and everything else
 * goes on. With a plain async memo, a click that leads to a fetch does nothing until the response is there, and so
 * does whatever else newly reads the data meanwhile. Show the wait with `isPending(() => data())`.
 *
 * Use this rather than `createDeferred`: that one counts a failed first fetch as an answer, and reads as `undefined`
 * while it is tried again (Solid 2.0.4). So here a failure is an answer, which throws when it is read.
 */
export const createDeferredFetch = <T>(fetch: (prev: T | undefined) => Promise<T>): Deferred<T> => {
  type Answer = { value: T } | { error: unknown; thrown?: boolean }
  const answer = createDeferred<Answer>((prev) =>
    fetch(prev && 'value' in prev ? prev.value : undefined).then(
      (value) => ({ value }),
      (error) => ({ error }),
    ),
  )
  const read = createMemo(() => {
    const a = answer()
    if (!('error' in a)) return a.value
    // An error boundary retries by running what has failed again, which is this memo
    // (untracked: what `fetch` depends on is for `answer` to follow)
    if (a.thrown) return untrack(() => fetch(undefined))
    a.thrown = true
    throw a.error
  })
  return Object.assign(() => read(), { refetch: () => void refresh(answer) })
}

/** Failures that say something about the resource itself, rather than about reaching the server. */
const isFinal = (e: unknown) =>
  [Code.NotFound, Code.PermissionDenied, Code.Unauthenticated].includes(ConnectError.from(e).code)

export type LiveQuery<T> = Accessor<T> & {
  /** Whether the last refetch failed, i.e. the value on screen may be out of date. */
  stale: Accessor<boolean>
}

/**
 * Reads a query that is refetched while it is on screen (polling, revalidation after a mutation).
 *
 * - Before the first response for `key` it suspends to the nearest `<Loading>` like any async memo, and a change of
 *   `key` holds the current screen until the new data is there: one resource never shows up as another.
 * - A refetch holds nothing (see `createDeferredFetch`).
 * - A refetch that fails keeps the last value and reports `stale()`. With a plain memo, one failed poll would replace
 *   the page, and the input in it, with the error view. A final failure (e.g. the resource was deleted) still throws.
 */
export const createLiveQuery = <K, T>(key: Accessor<K>, fetch: (key: K) => Promise<T>): LiveQuery<T> => {
  // a primitive, so that a key read from other live data does not restart the query when that data is refetched
  const currentKey = createMemo(key)
  const result = createMemo(() => {
    const k = currentKey()
    return createDeferredFetch<{ value: T; stale: boolean }>((prev) =>
      fetch(k).then(
        (value) => ({ value, stale: false }),
        (e) => {
          if (!prev || isFinal(e)) throw e
          return { value: prev.value, stale: true }
        },
      ),
    )
  })
  return Object.assign(() => result()().value, { stale: () => result()().stale })
}

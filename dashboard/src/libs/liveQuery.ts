import { type Accessor, createDeferred, createMemo, onCleanup, refresh, untrack } from 'solid-js'
import { createKeeper } from '/@/libs/recovery'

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
 *
 * @param seed An answer known already (e.g. of the last visit), to show until the first one is there.
 */
export const createDeferredFetch = <T>(
  fetch: (prev: T | undefined) => Promise<T>,
  seed?: () => T | undefined,
): Deferred<T> => {
  type Answer = { value: T } | { error: unknown; thrown?: boolean }
  let isFirst = true
  let refetching: ReturnType<typeof setTimeout> | undefined
  onCleanup(() => clearTimeout(refetching))
  const answer = createDeferred<Answer>((prev) => {
    if (isFirst) {
      isFirst = false
      const value = untrack(() => seed?.())
      if (value !== undefined) {
        refetching = setTimeout(() => refresh(answer))
        return Promise.resolve({ value })
      }
    }
    return fetch(prev && 'value' in prev ? prev.value : undefined).then(
      (value) => ({ value }),
      (error) => ({ error }),
    )
  })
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

/**
 * Reads a query that is refetched while it is on screen (polling, revalidation after a mutation).
 *
 * - Before the first response for `key` it suspends to the nearest `<Loading>` like any async memo, and a change of
 *   `key` holds the current screen until the new data is there: one resource never shows up as another.
 * - A refetch holds nothing (see `createDeferredFetch`).
 * - A refetch that fails keeps the last value and is retried (`createKeeper`). With a plain memo, one failed poll would
 *   replace the page, and the input in it. A failure that says something about the resource itself (e.g. it was
 *   deleted) still throws.
 *
 * @param known Answers known already, which are shown until the first response. See `known` in `/@/libs/api`.
 */
export const createLiveQuery = <K, T>(
  key: Accessor<K>,
  fetch: (key: K) => Promise<T>,
  known?: Map<K, T>,
): Accessor<T> => {
  // a primitive, so that a key read from other live data does not restart the query when that data is refetched
  const currentKey = createMemo(key)
  const result = createMemo(() => {
    const k = currentKey()
    const keep = createKeeper()
    // boxed, to tell an answer of `undefined` from none
    return createDeferredFetch<{ value: T }>(
      (last) =>
        keep(
          fetch(k).then((value) => {
            known?.set(k, value)
            return { value }
          }),
          last,
        ),
      () => {
        const value = known?.get(k)
        return value === undefined ? undefined : { value }
      },
    )
  })
  return () => result()().value
}

import { Code, type Interceptor } from '@connectrpc/connect'
import { createSignal, onCleanup, onSettled } from 'solid-js'
import { createSingleton } from '/@/libs/singleton'

/**
 * Getting data in spite of a backend that is down or slow. What could not be loaded is tried again in the background,
 * at once when the user comes back to the window. Only what stays broken is worth a word: the snackbar of `notice`.
 */

/** Until then, a retry may have solved it without anybody having to know. */
const noticeAfterMs = 3000
/** How long a request may take without a word. */
const slowAfterMs = 8000
const retryDelaysMs = [500, 1500, 3000, 5000, 10_000, 20_000, 30_000]
/** Data this fresh is not refetched when the user comes back. */
const freshForMs = 5000

// --- What to tell the user

/**
 * - 'missing': something could not be loaded, and a skeleton is in its place.
 * - 'stale': something could not be refetched, and the last answer is still on screen.
 * - 'slow': a request takes long.
 */
export type Notice = { kind: 'missing' | 'stale' | 'slow'; detail?: string }

const [notice, setNotice] = createSingleton(() => createSignal<Notice>())

export { notice }

/** Whether the notice was closed. It stays so until everything is fine again. */
let dismissed = false
export const dismissNotice = () => {
  dismissed = true
  updateNotice()
}

const updateNotice = () => {
  if (problems.size === 0) {
    if (solvedTimer !== undefined) return // about to know
    if (slowRequests === 0) dismissed = false
  }
  const [problem] = [...problems].sort((a) => (a.kind === 'missing' ? -1 : 1))
  if (dismissed || document.hidden) setNotice(undefined)
  else if (problem) {
    const detail = problem.error instanceof Error ? problem.error.message : undefined
    setNotice(noticeDue ? { kind: problem.kind, detail } : undefined)
  } else setNotice(slowRequests > 0 ? { kind: 'slow' } : undefined)
}

// --- What is broken

type Problem = {
  kind: 'missing' | 'stale'
  error: unknown
  /** What to do besides `retryAll`. */
  retry?: () => unknown
}

const problems = new Set<Problem>()
let attempts = 0
let attempting = false
let attemptTimer: ReturnType<typeof setTimeout> | undefined
let noticeTimer: ReturnType<typeof setTimeout> | undefined
let noticeDue = false
let solvedTimer: ReturnType<typeof setTimeout> | undefined

/** Whether an error says something about reaching the server, rather than about what was asked for. */
export const isTransient = (e: unknown): boolean =>
  e instanceof Error &&
  // not `instanceof ConnectError`, see `handleAPIError`
  e.name === 'ConnectError' &&
  [
    Code.Unavailable,
    Code.Unknown,
    Code.Internal,
    Code.DeadlineExceeded,
    Code.Aborted,
    Code.Canceled,
    Code.ResourceExhausted,
  ].includes((e as Error & { code: Code }).code)

/** Retries something until the returned function is called, which is to be done as soon as it works. */
export const reportProblem = (problem: Problem): (() => void) => {
  listen()
  problems.add(problem)
  clearTimeout(solvedTimer)
  solvedTimer = undefined
  scheduleAttempt()
  if (noticeTimer === undefined) startGracePeriod()
  updateNotice()
  return () => {
    problems.delete(problem)
    if (problems.size > 0) return
    // An attempt takes the failed block away, and puts it back if it fails again: not solved yet.
    clearTimeout(solvedTimer)
    solvedTimer = setTimeout(allSolved, 1000)
  }
}

/**
 * For data whose last answer stays on screen when a refetch fails: `keep(request, last)` settles with the answer, or
 * with the last one if the server cannot be reached, which is then retried. Other failures (the resource was deleted)
 * still throw, and so does a first request.
 */
export const createKeeper = () => {
  let solve: (() => void) | undefined
  let disposed = false
  const report = (problem?: Problem) => {
    const solveLast = solve
    solve = problem && !disposed ? reportProblem(problem) : undefined
    solveLast?.()
  }
  onCleanup(() => {
    disposed = true
    report()
  })
  return <T>(request: Promise<T>, last: T | undefined, retry?: () => unknown): Promise<T> =>
    request.then(
      (value) => {
        report()
        return value
      },
      (error) => {
        const keeps = last !== undefined && isTransient(error)
        report(keeps ? { kind: 'stale', error, retry } : undefined)
        if (keeps) return last
        throw error
      },
    )
}

const allSolved = () => {
  solvedTimer = undefined
  attempts = 0
  dismissed = false
  endGracePeriod()
  updateNotice()
}

const startGracePeriod = () => {
  endGracePeriod()
  noticeTimer = setTimeout(() => {
    noticeDue = true
    updateNotice()
  }, noticeAfterMs)
}

const endGracePeriod = () => {
  clearTimeout(noticeTimer)
  noticeTimer = undefined
  noticeDue = false
}

const scheduleAttempt = () => {
  // a hidden window goes on when it is visible again
  if (attemptTimer !== undefined || attempting || document.hidden) return
  attemptTimer = setTimeout(retryNow, retryDelaysMs[Math.min(attempts, retryDelaysMs.length - 1)])
}

export const retryNow = async () => {
  clearTimeout(attemptTimer)
  attemptTimer = undefined
  if (attempting) return
  attempting = true
  attempts++
  try {
    const { retryAll } = await import('/@/libs/session') // which imports this, by way of the API client
    // one request that hangs must not keep the others from being tried again
    await Promise.race([retryAll(), new Promise((resolve) => setTimeout(resolve, slowAfterMs))])
    await Promise.allSettled([...problems].map(async (p) => p.retry?.()))
  } finally {
    attempting = false
    if (problems.size > 0) scheduleAttempt()
  }
}

// --- Coming back to the window, or online

const returnListeners = new Set<() => void>()
let listening = false
const listen = () => {
  if (listening) return
  listening = true
  const onReturn = () => {
    if (document.hidden) return
    if (problems.size > 0) {
      attempts = 0
      void retryNow()
    }
    for (const listener of returnListeners) listener()
  }
  // Before `onReturn`: likely it only failed because the machine was asleep, so start over without a word
  document.addEventListener('visibilitychange', () => {
    dismissed = false
    if (problems.size > 0) startGracePeriod()
    updateNotice()
  })
  document.addEventListener('visibilitychange', onReturn)
  window.addEventListener('focus', onReturn)
  window.addEventListener('online', onReturn)
}

/**
 * Refetches what is on screen when the user comes back to the window, and `every` so many milliseconds while they look
 * at it. `refetch` must be quiet, i.e. of a `createLiveQuery` or `createDeferredFetch`.
 */
export const keepFresh = (refetch: () => unknown, { every }: { every?: number } = {}) => {
  onSettled(() => {
    listen()
    let last = Date.now()
    const run = () => {
      last = Date.now()
      void refetch()
    }
    const onReturn = () => {
      if (Date.now() - last > freshForMs) run()
    }
    const timer = every === undefined ? undefined : setInterval(() => document.hidden || run(), every)
    returnListeners.add(onReturn)
    return () => {
      clearInterval(timer)
      returnListeners.delete(onReturn)
    }
  })
}

// --- Slow requests

let slowRequests = 0

export const watchSlowRequests: Interceptor = (next) => async (req) => {
  if (req.stream) return next(req)
  let isSlow = false
  const timer = setTimeout(() => {
    isSlow = true
    slowRequests++
    updateNotice()
  }, slowAfterMs)
  try {
    return await next(req)
  } finally {
    clearTimeout(timer)
    if (isSlow) {
      slowRequests--
      updateNotice()
    }
  }
}

import type { UnaryRequest, UnaryResponse } from '@connectrpc/connect'
import { flush } from 'solid-js'
import { afterEach, beforeEach, expect, it, vi } from 'vitest'
import { dismissNotice, notice, watchSlowRequests } from './recovery'

beforeEach(() => void vi.useFakeTimers())
afterEach(() => void vi.useRealTimers())

const kind = () => {
  flush()
  return notice()?.kind
}

/** A request that takes until the returned function is called. */
const request = () => {
  let respond = () => {}
  const response = new Promise<UnaryResponse>((resolve) => {
    respond = () => resolve({} as UnaryResponse)
  })
  void watchSlowRequests(() => response)({ stream: false } as UnaryRequest)
  return async () => {
    respond()
    await vi.advanceTimersByTimeAsync(0)
  }
}

it('tells that a request takes long, until it is done', async () => {
  const respond = request()
  await vi.advanceTimersByTimeAsync(7000)
  expect(kind()).toBeUndefined()
  await vi.advanceTimersByTimeAsync(2000)
  expect(kind()).toBe('slow')
  await respond()
  expect(kind()).toBeUndefined()
})

it('does not tell again what was closed, but the next time', async () => {
  const respond = request()
  await vi.advanceTimersByTimeAsync(9000)
  dismissNotice()
  expect(kind()).toBeUndefined()
  await respond()
  const respondNext = request()
  await vi.advanceTimersByTimeAsync(9000)
  expect(kind()).toBe('slow')
  await respondNext()
})

import type { JSX } from '@solidjs/web'
import { Errored, Loading, type ParentComponent } from 'solid-js'

/**
 * OptionalBoundary wraps a detail that the rest of the block can do without: a commit message, a button only owners
 * have. While its data is loading, or if it cannot be loaded, `fallback` (by default nothing) stands in for it, so
 * that a secondary request never hides the primary data around it.
 *
 * Data the block is about belongs under a SectionBoundary, which reports the failure and offers a retry.
 */
export const OptionalBoundary: ParentComponent<{ fallback?: JSX.Element }> = (props) => (
  <Errored fallback={(_error) => props.fallback}>
    <Loading fallback={props.fallback}>{props.children}</Loading>
  </Errored>
)

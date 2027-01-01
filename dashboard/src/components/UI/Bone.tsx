import type { Component } from 'solid-js'

/** A placeholder of a block of its own size, e.g. an icon or a control: `<Bone class="size-6 rounded-full" />`. */
export const Bone: Component<{ class?: string }> = (props) => <div class={['bone', props.class]} />

/**
 * A placeholder of one line of text. As high as a line of the text around it, so that the text takes its place without
 * moving anything: give it the same font classes (on itself or a parent) as the text.
 */
export const BoneText: Component<{ class?: string }> = (props) => <div class={['bone-text', props.class]} />

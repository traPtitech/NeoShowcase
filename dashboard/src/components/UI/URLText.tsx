import type { Component } from 'solid-js'
import { ToolTip } from './ToolTip'

export interface URLTextProps {
  href: string
  text: string
}

export const URLText: Component<URLTextProps> = (props) => {
  return (
    <ToolTip content={props.href} disabled={props.text === props.href}>
      <a class="text-regular text-text-link" href={props.href} target="_blank" rel="noreferrer">
        {props.text}
        <span class="i-material-symbols:open-in-new ml-1 inline-block align-text-bottom text-xl/5" />
      </a>
    </ToolTip>
  )
}

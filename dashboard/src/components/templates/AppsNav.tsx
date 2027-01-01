import type { Component } from 'solid-js'
import { Button } from '../UI/Button'
import { Nav } from './Nav'

/** Next to the tabs, or next to the title on a phone, where the tabs take all the room. */
export const AddNewAppButton: Component = () => (
  <a href="/apps/new">
    <Button variants="primary" size="medium" leftIcon={<div class="i-material-symbols:add shrink-0 text-2xl/6" />}>
      Add New App
    </Button>
  </a>
)

export const AppsNav: Component = () => {
  return (
    <Nav
      title="Apps"
      action={
        <div class="ml-auto shrink-0 md:hidden">
          <AddNewAppButton />
        </div>
      }
    />
  )
}

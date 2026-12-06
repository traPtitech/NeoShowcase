import { createForm, Form } from '@formisch/solid/v2'
import { useNavigate } from '@solidjs/router'
import type { Component } from 'solid-js'
import { Button } from '/@/components/UI/Button'
import { createGroup } from '../createGroup'
import { applicationGroupSchema } from '../schema/applicationGroupSchema'
import GroupNameField from './GroupNameField'

const CreateForm: Component = () => {
  const navigate = useNavigate()
  const form = createForm({ schema: applicationGroupSchema, initialInput: { name: '' } })

  return (
    <Form
      of={form}
      onSubmit={async (output) => {
        const group = await createGroup(output.name)
        if (group) navigate(`/groups/${group.id}`)
      }}
    >
      <div class="flex w-full flex-col items-end gap-10">
        <div class="bg-ui-primary mx-auto flex w-full flex-col gap-6 rounded-lg px-6 py-5">
          <div class="caption-regular text-text-grey">
            グループにまとめたアプリ同士は URL を入れ子にでき (例: example.trap.show/ と example.trap.show/api)、
            グループのオーナーはグループ内のすべてのアプリを操作できます。
          </div>
          <GroupNameField form={form} />
        </div>
        <Button
          variants="primary"
          size="medium"
          rightIcon={<div class="i-material-symbols:arrow-forward shrink-0 text-2xl/6" />}
          type="submit"
          disabled={form.isSubmitting}
          loading={form.isSubmitting}
        >
          Create
        </Button>
      </div>
    </Form>
  )
}

export default CreateForm

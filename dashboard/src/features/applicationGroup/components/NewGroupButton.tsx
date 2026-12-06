import { createForm, Form, reset } from '@formisch/solid/v2'
import type { Component } from 'solid-js'
import type { ApplicationGroup } from '/@/api/neoshowcase/protobuf/gateway_pb'
import { Button } from '/@/components/UI/Button'
import useModal from '/@/libs/useModal'
import { createGroup } from '../createGroup'
import { applicationGroupSchema } from '../schema/applicationGroupSchema'
import GroupNameField from './GroupNameField'

/**
 * A button that creates a group in a modal, and passes the created group to `onCreated`.
 * The modal cannot be closed while the group is being created.
 */
const NewGroupButton: Component<{ onCreated: (group: ApplicationGroup) => void }> = (props) => {
  const form = createForm({ schema: applicationGroupSchema, initialInput: { name: '' } })
  const { Modal, open, close } = useModal({
    get dismissible() {
      return !form.isSubmitting
    },
  })

  const openEmpty = () => {
    reset(form)
    open()
  }

  return (
    <>
      <Button
        variants="border"
        size="medium"
        type="button"
        leftIcon={<div class="i-material-symbols:add shrink-0 text-2xl/6" />}
        onClick={openEmpty}
      >
        New Group
      </Button>
      <Modal.Container>
        <Form
          of={form}
          onSubmit={async (output) => {
            const group = await createGroup(output.name)
            if (!group) return
            props.onCreated(group)
            close()
          }}
        >
          <Modal.Header>New Group</Modal.Header>
          <Modal.Body>
            <GroupNameField form={form} />
          </Modal.Body>
          <Modal.Footer>
            <Button variants="text" size="medium" type="button" onClick={close} disabled={form.isSubmitting}>
              Cancel
            </Button>
            <Button
              variants="primary"
              size="medium"
              type="submit"
              disabled={form.isSubmitting}
              loading={form.isSubmitting}
            >
              Create
            </Button>
          </Modal.Footer>
        </Form>
      </Modal.Container>
    </>
  )
}

export default NewGroupButton

import { createForm, Form } from '@formisch/solid/v2'
import { type Component, untrack } from 'solid-js'
import type { ApplicationGroup } from '/@/api/neoshowcase/protobuf/gateway_pb'
import FormBox from '/@/components/layouts/FormBox'
import { Button } from '/@/components/UI/Button'
import { client, handleAPIError } from '/@/libs/api'
import { syncFormWithServer } from '/@/libs/serverForm'
import { toast } from '/@/libs/toast'
import { type ApplicationGroupInput, applicationGroupSchema } from '../schema/applicationGroupSchema'
import GroupNameField from './GroupNameField'

type Props = {
  group: ApplicationGroup
  hasPermission: boolean
  refetch: () => void
}

const toInput = (group: ApplicationGroup): ApplicationGroupInput => ({ name: group.name })

const GeneralConfigForm: Component<Props> = (props) => {
  const form = createForm({
    schema: applicationGroupSchema,
    initialInput: untrack(() => toInput(props.group)),
  })
  const sync = syncFormWithServer(form, { key: () => props.group.id, input: () => toInput(props.group) })

  return (
    <Form
      of={form}
      onSubmit={async (output) => {
        const submitted = sync.snapshot()
        try {
          await client.updateApplicationGroup({ id: props.group.id, name: output.name })
          sync.markSaved(submitted)
          toast.success('グループ名を更新しました')
          props.refetch()
        } catch (e) {
          handleAPIError(e, 'グループ名の更新に失敗しました')
        }
      }}
    >
      <FormBox.Container>
        <FormBox.Forms>
          <GroupNameField form={form} readOnly={!props.hasPermission} />
        </FormBox.Forms>
        <FormBox.Actions>
          <Button
            variants="primary"
            size="small"
            type="submit"
            disabled={!form.isDirty || form.isSubmitting || !props.hasPermission}
            loading={form.isSubmitting}
            tooltip={{
              content: !props.hasPermission ? '設定を変更するにはグループのオーナーになる必要があります' : undefined,
            }}
          >
            Save
          </Button>
        </FormBox.Actions>
      </FormBox.Container>
    </Form>
  )
}

export default GeneralConfigForm

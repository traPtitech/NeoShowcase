import { Field, type FormStore } from '@formisch/solid/v2'
import type { Component } from 'solid-js'
import { TextField } from '/@/components/UI/TextField'
import type { applicationGroupSchema } from '../schema/applicationGroupSchema'

const GroupNameField: Component<{ form: FormStore<typeof applicationGroupSchema>; readOnly?: boolean }> = (props) => (
  <Field of={props.form} path={['name']}>
    {(field) => (
      <TextField
        label="Group Name"
        required
        {...field.props}
        value={field.input ?? ''}
        error={field.errors?.[0]}
        readOnly={props.readOnly}
      />
    )}
  </Field>
)

export default GroupNameField

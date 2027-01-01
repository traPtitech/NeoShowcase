import { useNavigate } from '@solidjs/router'
import { type Component, createSignal } from 'solid-js'
import type { Application, Repository } from '/@/api/neoshowcase/protobuf/gateway_pb'
import FormBox from '/@/components/layouts/FormBox'
import { FormItem } from '/@/components/templates/FormItem'
import { Button } from '/@/components/UI/Button'
import ModalDeleteConfirm from '/@/components/UI/ModalDeleteConfirm'
import { client } from '/@/libs/api'
import { originToIcon, repositoryURLToOrigin } from '/@/libs/application'
import { createMutation } from '/@/libs/mutation'
import { toast } from '/@/libs/toast'
import useModal from '/@/libs/useModal'

type Props = {
  repo: Repository
  apps: Application[]
  hasPermission: boolean
}

const DeleteForm: Component<Props> = (props) => {
  const { Modal, open, close } = useModal()
  const navigate = useNavigate()

  const canDeleteRepository = () => props.apps.length === 0

  // 確認ダイアログを開いた時点のリポジトリ (開いたまま別のリポジトリに移っても、そちらを削除しない)
  const [target, setTarget] = createSignal<string>()
  const openConfirm = () => {
    setTarget(props.repo.id)
    open()
  }

  const deleteRepository = createMutation(async () => {
    const repositoryId = target()
    if (repositoryId !== props.repo.id) return close()
    await client.deleteRepository({ repositoryId })
    toast.success('リポジトリを削除しました')
    close()
    navigate('/apps')
  }, 'リポジトリの削除に失敗しました')

  return (
    <>
      <FormBox.Container>
        <FormBox.Forms>
          <FormItem title="Delete Repository">
            <div class="caption-regular text-text-grey">
              リポジトリを削除するには、このリポジトリ内のすべてのアプリケーションを削除する必要があります。
            </div>
          </FormItem>
        </FormBox.Forms>
        <FormBox.Actions>
          <Button
            variants="primaryError"
            size="small"
            onClick={openConfirm}
            type="button"
            disabled={!canDeleteRepository() || !props.hasPermission}
            tooltip={{
              content: !props.hasPermission
                ? 'リポジトリを削除するにはオーナーになる必要があります'
                : !canDeleteRepository()
                  ? 'リポジトリ内にアプリケーションが存在するため削除できません'
                  : undefined,
            }}
          >
            Delete Repository
          </Button>
        </FormBox.Actions>
      </FormBox.Container>
      <Modal.Container>
        <Modal.Header>Delete Repository</Modal.Header>
        <Modal.Body>
          <ModalDeleteConfirm>
            {originToIcon(repositoryURLToOrigin(props.repo.url), 24)}
            {props.repo.name}
          </ModalDeleteConfirm>
        </Modal.Body>
        <Modal.Footer>
          <Button variants="text" size="medium" onClick={close} type="button">
            No, Cancel
          </Button>
          <Button
            variants="primaryError"
            size="medium"
            onClick={deleteRepository.run}
            loading={deleteRepository.pending()}
            type="button"
          >
            Yes, Delete
          </Button>
        </Modal.Footer>
      </Modal.Container>
    </>
  )
}

export default DeleteForm

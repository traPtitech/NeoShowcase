import { DataTable } from '/@/components/layouts/DataTable'
import OwnerList from '/@/components/templates/OwnerList'
import { useRepositoryData } from '/@/features/repository/data'
import { client } from '/@/libs/api'
import { createOwners } from '/@/libs/owners'
import { users, usersFromIds } from '/@/libs/session'

export default () => {
  const { repo, refetch, hasPermission } = useRepositoryData()

  const owners = createOwners({
    label: 'リポジトリオーナー',
    id: () => repo().id,
    ownerIds: () => repo().ownerIds,
    fetch: async (id) => (await client.getRepository({ repositoryId: id })).ownerIds,
    save: (id, ownerIds) => client.updateRepository({ id, ownerIds: { ownerIds } }),
    refetch,
  })

  return (
    <DataTable.Container>
      <DataTable.Title>Owners</DataTable.Title>
      <DataTable.SubTitle>オーナーはリポジトリ設定の変更が可能になります</DataTable.SubTitle>
      <OwnerList
        owners={usersFromIds(owners.ownerIds())}
        users={users()}
        handleAddOwner={owners.add}
        handleDeleteOwner={owners.remove}
        hasPermission={hasPermission()}
      />
    </DataTable.Container>
  )
}

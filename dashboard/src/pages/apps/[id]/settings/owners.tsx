import { DataTable } from '/@/components/layouts/DataTable'
import OwnerList from '/@/components/templates/OwnerList'
import { useApplicationData } from '/@/features/application/data'
import { client } from '/@/libs/api'
import { createOwners } from '/@/libs/owners'
import { users, usersFromIds } from '/@/libs/session'

export default () => {
  const { app, refetch, hasPermission } = useApplicationData()

  const owners = createOwners({
    label: 'アプリケーションオーナー',
    id: () => app().id,
    ownerIds: () => app().ownerIds,
    fetch: async (id) => (await client.getApplication({ id })).ownerIds,
    save: (id, ownerIds) => client.updateApplication({ id, ownerIds: { ownerIds } }),
    refetch,
  })

  return (
    <DataTable.Container>
      <DataTable.Title>Owners</DataTable.Title>
      <DataTable.SubTitle>
        オーナーはアプリ設定の変更, アプリログ/メトリクスの閲覧, 環境変数の閲覧, ビルドログの閲覧が可能になります
      </DataTable.SubTitle>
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

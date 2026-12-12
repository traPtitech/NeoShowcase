import { Show } from 'solid-js'
import { DataTable } from '/@/components/layouts/DataTable'
import EnvVarConfigForm from '/@/features/application/components/form/EnvVarConfigForm'
import { useApplicationData } from '/@/features/application/data'
import { getEnvVars, revalidateEnvVars } from '/@/libs/api'
import { createLiveQuery } from '/@/libs/liveQuery'

export default () => {
  const { app, hasPermission, refetch: refetchApp } = useApplicationData()
  // 閲覧権限のないユーザーには取得しない
  const envVars = createLiveQuery(
    () => (hasPermission() ? app().id : undefined),
    async (id) => (id === undefined ? undefined : getEnvVars(id)),
  )
  const refetch = () => {
    revalidateEnvVars(app().id)
    refetchApp()
  }

  return (
    <DataTable.Container>
      <DataTable.Title>Environment Variables</DataTable.Title>
      <Show
        when={hasPermission()}
        fallback={
          <DataTable.SubTitle>環境変数の閲覧・設定はアプリケーションのオーナーのみが行えます</DataTable.SubTitle>
        }
      >
        <Show when={envVars()}>
          {(envVars) => <EnvVarConfigForm appId={app().id} envVars={envVars()} refetch={refetch} />}
        </Show>
      </Show>
    </DataTable.Container>
  )
}

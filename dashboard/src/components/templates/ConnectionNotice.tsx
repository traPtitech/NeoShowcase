import { type Component, createEffect, createMemo } from 'solid-js'
import { dismissNotice, type Notice, notice, retryNow } from '/@/libs/recovery'
import { toast } from '/@/libs/toast'

const messages: Record<Notice['kind'], string> = {
  missing: 'データを読み込めません。自動で再試行しています',
  stale: '最新の情報を取得できません。自動で再試行しています',
  slow: 'サーバーの応答に時間がかかっています',
}

/** The snackbar that says that the backend is down or slow (`/@/libs/recovery`). Mount once at the app root. */
export const ConnectionNotice: Component = () => {
  // the last one, to show while the snackbar leaves
  const current = createMemo<Notice>((prev) => notice() ?? prev ?? { kind: 'slow' })
  let id: number | undefined

  createEffect(
    () => notice() !== undefined,
    (show) => {
      if (show) {
        id ??= toast.notice(() => ({
          variant: current().kind === 'slow' ? 'loading' : 'warning',
          message: (
            <>
              {messages[current().kind]}
              {current().detail && <div class="caption-regular text-text-grey">{current().detail}</div>}
            </>
          ),
          action: current().kind === 'slow' ? undefined : { label: '今すぐ再試行', run: retryNow },
          onClose: dismissNotice,
        }))
      } else if (id !== undefined) {
        toast.dismiss(id)
        id = undefined
      }
    },
  )
  return null
}

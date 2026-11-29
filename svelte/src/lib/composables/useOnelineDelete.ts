import { get } from 'svelte/store'

import useAuthStore from '#lib/stores/auth.ts'
import { showConfirm } from '#shared/ui/confirm/confirm.ts'
import { showToast } from '#shared/ui/toast/toast.ts'
import httpy from '#shared/utils/httpy.ts'

export interface OnelineRow {
  id: number
  user_id: number
}

interface UseOnelineDeleteOptions {
  onSuccess?: (row: OnelineRow) => void | Promise<void>
}

export const useOnelineDelete = (options: UseOnelineDeleteOptions = {}) => {
  const auth = useAuthStore()

  const del = async (row: OnelineRow) => {
    const canDelete = get(auth.canDelete)(row.user_id)
    if (!canDelete) return
    const ok = await showConfirm('이 한줄잡담을 삭제하시겠습니까?')
    if (!ok) return

    const [, err] = await httpy.delete(`/api/onelines/${row.id}`)
    if (err) {
      console.error(err)
      showToast(err.message || '삭제 실패')
      return
    }

    if (options.onSuccess) await options.onSuccess(row)
    showToast('삭제 완료')
  }

  return { del, canDelete: auth.canDelete }
}

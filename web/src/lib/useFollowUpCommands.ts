import { useMutation, useQueryClient } from '@tanstack/react-query'
import { api, errorMessage } from './api'
import type { FollowUpAction, UpdateFollowUpPayload } from './types'
import { useToast } from '../context/ToastContext'

const successLabels: Record<FollowUpAction, string> = {
  update_note: '备注已更新',
  pause: '已暂停持续关注',
  resume: '已恢复持续关注',
  cancel: '已取消该关注，历史执行记录仍会保留',
}

export function useFollowUpCommands() {
  const queryClient = useQueryClient()
  const { showToast } = useToast()

  const invalidate = (id: string) => {
    void queryClient.invalidateQueries({ queryKey: ['follow-ups'] })
    void queryClient.invalidateQueries({ queryKey: ['follow-up', id] })
  }

  const update = useMutation({
    mutationFn: (payload: UpdateFollowUpPayload) => api.updateFollowUp(payload),
    onSuccess: (data, variables) => {
      showToast(successLabels[variables.action])
      invalidate(data.follow_up.id)
    },
    onError: (error) => showToast(errorMessage(error), 'error'),
  })

  const retry = useMutation({
    mutationFn: (id: string) => api.retryFollowUp(id),
    onSuccess: (data) => {
      showToast('已允许重试，将在下一次 NAS 任务中创建新的执行记录')
      invalidate(data.follow_up.id)
    },
    onError: (error) => showToast(errorMessage(error), 'error'),
  })

  return { update, retry }
}

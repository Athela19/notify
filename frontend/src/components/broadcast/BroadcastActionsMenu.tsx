import type { Broadcast } from '../../types/broadcast.ts'
import type { RowAction } from '../ui/RowActionsMenu.tsx'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'

type Props = {
  broadcast: Broadcast
  onDetail: (broadcast: Broadcast) => void
  onCancel: (broadcast: Broadcast) => void
  onEditSchedule?: (broadcast: Broadcast) => void
  align?: 'left' | 'right'
}

export default function BroadcastActionsMenu({
  broadcast,
  onDetail,
  onCancel,
  onEditSchedule,
  align = 'right',
}: Props) {
  const items: RowAction[] = [
    { label: 'Detail', onSelect: () => onDetail(broadcast) },
  ]
  const actions = broadcast.allowed_actions
  const canEdit = actions ? actions.includes('edit_schedule') : broadcast.status === 'scheduled'
  const canCancel = actions
    ? actions.includes('cancel')
    : broadcast.status === 'scheduled' ||
      broadcast.status === 'queued' ||
      broadcast.status === 'running'
  if (canEdit && onEditSchedule) {
    items.push({ label: 'Ubah jadwal', onSelect: () => onEditSchedule(broadcast) })
  }
  if (canCancel) {
    items.push({
      label: broadcast.status === 'scheduled' ? 'Batalkan jadwal' : 'Batalkan',
      danger: true,
      onSelect: () => onCancel(broadcast),
    })
  }

  return (
    <RowActionsMenu
      label={`Aksi untuk siaran ${broadcast.name || broadcast.id}`}
      items={items}
      align={align}
    />
  )
}

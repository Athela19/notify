import type { Broadcast } from '../../types/broadcast.ts'
import type { RowAction } from '../ui/RowActionsMenu.tsx'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'

type Props = {
  broadcast: Broadcast
  onDetail: (broadcast: Broadcast) => void
  onCancel: (broadcast: Broadcast) => void
  align?: 'left' | 'right'
}

export default function BroadcastActionsMenu({
  broadcast,
  onDetail,
  onCancel,
  align = 'right',
}: Props) {
  const items: RowAction[] = [
    { label: 'Lihat detail', onSelect: () => onDetail(broadcast) },
  ]
  if (broadcast.status === 'queued' || broadcast.status === 'running') {
    items.push({ label: 'Batalkan', danger: true, onSelect: () => onCancel(broadcast) })
  }

  return (
    <RowActionsMenu
      label={`Aksi untuk siaran ${broadcast.name || broadcast.id}`}
      items={items}
      align={align}
    />
  )
}

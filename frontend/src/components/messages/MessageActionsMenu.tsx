import type { Message } from '../../types/message.ts'
import type { RowAction } from '../ui/RowActionsMenu.tsx'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'

type Props = {
  message: Message
  onDetail: (message: Message) => void
  onResend: (message: Message) => void
  onHide: (message: Message) => void
  align?: 'left' | 'right'
}

export default function MessageActionsMenu({
  message,
  onDetail,
  onResend,
  onHide,
  align = 'right',
}: Props) {
  const items: RowAction[] = [
    { label: 'Lihat detail', onSelect: () => onDetail(message) },
  ]
  const canResend = message.allowed_actions
    ? message.allowed_actions.includes('resend')
    : message.direction === 'outbound' && message.status === 'failed'
  if (canResend) {
    items.push({ label: 'Kirim ulang', onSelect: () => onResend(message) })
  }
  const canHide = message.allowed_actions ? message.allowed_actions.includes('hide') : true
  if (canHide) {
    items.push({ label: 'Hapus', danger: true, onSelect: () => onHide(message) })
  }

  return (
    <RowActionsMenu
      label={`Aksi untuk pesan ${message.to ?? ''}`}
      items={items}
      align={align}
    />
  )
}

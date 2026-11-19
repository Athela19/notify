import type { Device } from '../../types/device.ts'
import type { RowAction } from '../ui/RowActionsMenu.tsx'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'

type Props = {
  device: Device
  onConnect: (device: Device) => void
  onDisconnect: (device: Device) => void
  onLogout: (device: Device) => void
  onDeactivate: (device: Device) => void
  onActivate: (device: Device) => void
  onDelete: (device: Device) => void
  align?: 'left' | 'right'
}

export default function DeviceActionsMenu({
  device,
  onConnect,
  onDisconnect,
  onLogout,
  onDeactivate,
  onActivate,
  onDelete,
  align = 'right',
}: Props) {
  const status = device.status
  const items: RowAction[] = []

  if (status !== 'connected' && status !== 'suspended') {
    items.push({ label: 'Connect', onSelect: () => onConnect(device) })
  }
  if (status === 'connected') {
    items.push({ label: 'Disconnect', onSelect: () => onDisconnect(device) })
  }
  if (status === 'connected' || status === 'disconnected') {
    items.push({ label: 'Nonaktifkan', onSelect: () => onDeactivate(device) })
    items.push({ label: 'Logout', onSelect: () => onLogout(device) })
  }
  if (status === 'suspended') {
    items.push({ label: 'Aktifkan', onSelect: () => onActivate(device) })
  }
  items.push({ label: 'Hapus', danger: true, onSelect: () => onDelete(device) })

  return <RowActionsMenu label={`Aksi untuk ${device.name}`} items={items} align={align} />
}

import type { Device, DeviceAction } from '../../types/device.ts'
import type { RowAction } from '../ui/RowActionsMenu.tsx'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'

type Props = {
  device: Device
  onConnect: (device: Device) => void
  onDisconnect: (device: Device) => void
  onLogout: (device: Device) => void
  onDeactivate: (device: Device) => void
  onActivate: (device: Device) => void
  onReconnect?: (device: Device) => void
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
  onReconnect,
  onDelete,
  align = 'right',
}: Props) {
  const status = device.status
  const actions = device.allowed_actions
  const has = (action: DeviceAction): boolean =>
    actions
      ? actions.includes(action)
      : fallbackActions(status).includes(action)

  const items: RowAction[] = []

  if (has('reconnect') && onReconnect) {
    items.push({ label: 'Reconnect', onSelect: () => onReconnect(device) })
  } else if (has('connect')) {
    items.push({ label: 'Connect', onSelect: () => onConnect(device) })
  }
  if (has('disconnect')) {
    items.push({ label: 'Disconnect', onSelect: () => onDisconnect(device) })
  }
  if (has('deactivate')) {
    items.push({ label: 'Nonaktifkan', onSelect: () => onDeactivate(device) })
  }
  if (has('logout')) {
    items.push({ label: 'Logout', onSelect: () => onLogout(device) })
  }
  if (has('activate')) {
    items.push({ label: 'Aktifkan', onSelect: () => onActivate(device) })
  }
  items.push({ label: 'Hapus', danger: true, onSelect: () => onDelete(device) })

  return <RowActionsMenu label={`Aksi untuk ${device.name}`} items={items} align={align} />
}

function fallbackActions(status: Device['status']): DeviceAction[] {
  switch (status) {
    case 'connected':
      return ['disconnect', 'logout', 'deactivate', 'delete']
    case 'disconnected':
      return ['connect', 'logout', 'deactivate', 'delete']
    case 'suspended':
      return ['activate', 'delete']
    default:
      return ['connect', 'delete']
  }
}

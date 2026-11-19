import type { Device } from '../../types/device.ts'
import Dialog from '../ui/Dialog.tsx'
import PairingPanel from './PairingPanel.tsx'

type Props = {
  device: Device | null
  onClose: () => void
  onConnected?: (device: Device) => void
}

export default function PairingDialog({ device, onClose, onConnected }: Props) {
  const open = Boolean(device)
  const title = device ? `Hubungkan ${device.name}` : 'Hubungkan perangkat'

  return (
    <Dialog open={open} title={title} onClose={onClose} className="max-w-lg">
      {device && (
        <PairingPanel
          device={device}
          onConnected={(next) => {
            onConnected?.(next)
            onClose()
          }}
          onCancel={onClose}
        />
      )}
    </Dialog>
  )
}

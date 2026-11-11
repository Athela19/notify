import { useEffect } from 'react'
import Alert from '../ui/Alert.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import { useDeleteDevice } from '../../hooks/useDevices.ts'
import { errorMessage } from '../../lib/errors.ts'
import type { Device } from '../../types/device.ts'

type Props = {
  device: Device | null
  onClose: () => void
  onDeleted: (name: string) => void
}

export default function DeleteDeviceDialog({ device, onClose, onDeleted }: Props) {
  const remove = useDeleteDevice()

  useEffect(() => {
    if (device) {
      remove.reset()
    }
  }, [device?.id]) // reset error when opening for a device

  function confirm() {
    if (!device) {
      return
    }
    remove.mutate(device, {
      onSuccess: () => {
        onDeleted(device.name)
        onClose()
      },
    })
  }

  return (
    <Dialog
      open={device !== null}
      onClose={onClose}
      title="Hapus device?"
      description={
        device
          ? `Device “${device.name}” akan dihapus dari daftar. Pairing WhatsApp belum tersedia pada tahap ini.`
          : undefined
      }
    >
      <div className="space-y-4">
        {remove.isError && <Alert tone="error">{errorMessage(remove.error)}</Alert>}
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={onClose} disabled={remove.isPending}>
            Batal
          </Button>
          <Button type="button" variant="destructive" loading={remove.isPending} onClick={confirm}>
            Hapus
          </Button>
        </div>
      </div>
    </Dialog>
  )
}

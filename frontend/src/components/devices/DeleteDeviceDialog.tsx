import { Loader2 } from 'lucide-react'
import { useEffect } from 'react'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import { useDeleteDevice } from '../../hooks/useDevices.ts'
import { errorMessage } from '../../lib/errors.ts'
import type { Device } from '../../types/device.ts'

type Props = {
  device: Device | null
  onClose: () => void
  onDeleted: (name: string) => void
  onError: (message: string) => void
}

export default function DeleteDeviceDialog({ device, onClose, onDeleted, onError }: Props) {
  const remove = useDeleteDevice()

  useEffect(() => {
    if (device) {
      remove.reset()
    }
  }, [device?.id])

  function confirm() {
    if (!device) {
      return
    }
    remove.mutate(device, {
      onSuccess: () => {
        onDeleted(device.name)
        onClose()
      },
      onError: (err) => {
        onError(errorMessage(err))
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
        device ? `Device “${device.name}” akan dihapus dari daftar.` : undefined
      }
    >
      {remove.isPending ? (
        <div className="flex justify-center py-8">
          <Loader2 className="h-8 w-8 animate-spin text-brand-500" aria-hidden="true" />
          <span className="sr-only">Menghapus</span>
        </div>
      ) : (
        <div className="flex justify-end gap-2">
          <Button type="button" variant="outline" onClick={onClose}>
            Batal
          </Button>
          <Button type="button" variant="destructive" onClick={confirm}>
            Hapus
          </Button>
        </div>
      )}
    </Dialog>
  )
}

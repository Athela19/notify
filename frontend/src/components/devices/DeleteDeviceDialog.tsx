import { Loader2 } from 'lucide-react'
import { useEffect, useState } from 'react'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import { ModalMessage, ModalStage } from '../ui/ModalStage.tsx'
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
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (device) {
      remove.reset()
      setError(null)
    }
  }, [device?.id])

  function confirm() {
    if (!device) {
      return
    }
    setError(null)
    remove.mutate(device, {
      onSuccess: () => {
        onDeleted(device.name)
        onClose()
      },
      onError: (err) => {
        setError(errorMessage(err))
      },
    })
  }

  return (
    <Dialog open={device !== null} onClose={onClose} title="Hapus device?">
      <div className="space-y-4">
        {remove.isPending && (
          <ModalStage>
            <Loader2 className="h-8 w-8 animate-spin text-brand-500" aria-hidden="true" />
            <span className="sr-only">Menghapus</span>
          </ModalStage>
        )}

        <ModalMessage
          title={error ? 'Gagal menghapus.' : undefined}
          detail={
            error ??
            (device ? `Device “${device.name}” akan dihapus dari daftar.` : undefined)
          }
          tone={error ? 'error' : 'neutral'}
        />

        {!remove.isPending && (
          <div className="flex justify-end gap-2">
            <Button type="button" variant="outline" onClick={onClose}>
              Batal
            </Button>
            <Button type="button" variant="destructive" onClick={confirm}>
              {error ? 'Coba lagi' : 'Hapus'}
            </Button>
          </div>
        )}
      </div>
    </Dialog>
  )
}

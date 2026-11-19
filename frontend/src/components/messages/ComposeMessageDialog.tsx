import { useEffect, useRef, useState } from 'react'
import { useSendMessage } from '../../hooks/useMessages.ts'
import { errorMessage } from '../../lib/errors.ts'
import type { Device } from '../../types/device.ts'
import type { NewRecipient } from './SelectRecipientDialog.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'
import Select from '../ui/Select.tsx'

type Props = {
  open: boolean
  devices: Device[]
  recipient: NewRecipient | null
  onClose: () => void
  onBack: () => void
  onSent: (conversationId: string, deviceId: string) => void
  onError: (message: string) => void
}

export default function ComposeMessageDialog({
  open,
  devices,
  recipient,
  onClose,
  onBack,
  onSent,
  onError,
}: Props) {
  const [deviceId, setDeviceId] = useState('')
  const [text, setText] = useState('')
  const send = useSendMessage()
  const resetSend = send.reset
  const wasOpen = useRef(false)

  useEffect(() => {
    if (!open || !recipient) {
      wasOpen.current = false
      return
    }
    if (wasOpen.current) {
      return
    }
    wasOpen.current = true
    setDeviceId(recipient.deviceId)
    setText('')
    resetSend()
  }, [open, recipient, resetSend])

  const selectedDevice = devices.find((device) => device.id === deviceId)
  const deviceReady = selectedDevice?.status === 'connected'
  const to = recipient?.to ?? ''

  return (
    <Dialog
      open={open && !!recipient}
      title="Tulis pesan"
      description={recipient ? `Kirim pesan ke ${recipient.display}` : undefined}
      onClose={onClose}
      className="max-w-lg"
    >
      <form
        className="space-y-4"
        onSubmit={(event) => {
          event.preventDefault()
          if (!recipient || !deviceReady || !text.trim() || send.isPending) {
            return
          }
          send.mutate(
            { device_id: deviceId, to, text: text.trim() },
            {
              onSuccess: (data) => onSent(data.message.conversation_id, deviceId),
              onError: (err) => onError(errorMessage(err)),
            },
          )
        }}
      >
        <Select
          label="Perangkat"
          value={deviceId}
          onValueChange={setDeviceId}
          placeholder="Pilih perangkat"
          hint={
            deviceId && !deviceReady ? 'Perangkat harus terhubung sebelum mengirim.' : undefined
          }
          options={devices
            .filter((device) => device.status === 'connected' || device.id === deviceId)
            .map((device) => ({
              value: device.id,
              label: `${device.name}${device.phone_number ? ` · ${device.phone_number}` : ''}`,
            }))}
        />

        <Input label="Nomor tujuan" value={to} readOnly />

        <Input
          label="Pesan"
          value={text}
          onChange={(event) => setText(event.target.value)}
          placeholder="Tulis pesan…"
          disabled={!deviceReady || send.isPending}
          autoFocus
        />

        <div className="flex justify-end gap-2 pt-1">
          <Button type="button" variant="ghost" onClick={onBack} disabled={send.isPending}>
            Kembali
          </Button>
          <Button type="submit" loading={send.isPending} disabled={!deviceReady || !text.trim()}>
            Kirim
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

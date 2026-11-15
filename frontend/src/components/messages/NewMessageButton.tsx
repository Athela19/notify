import { Plus } from 'lucide-react'
import { useState } from 'react'
import type { Device } from '../../types/device.ts'
import type { Conversation } from '../../types/message.ts'
import Button from '../ui/Button.tsx'
import ComposeMessageDialog from './ComposeMessageDialog.tsx'
import SelectRecipientDialog, { type NewRecipient } from './SelectRecipientDialog.tsx'

type Props = {
  devices: Device[]
  initialDeviceId?: string
  onOpenChat: (conversation: Conversation) => void
  onSent: (conversationId: string, deviceId: string) => void
  onError: (message: string) => void
  className?: string
}

export default function NewMessageButton({
  devices,
  initialDeviceId,
  onOpenChat,
  onSent,
  onError,
  className,
}: Props) {
  const [pickOpen, setPickOpen] = useState(false)
  const [recipient, setRecipient] = useState<NewRecipient | null>(null)

  return (
    <>
      <Button
        className={className}
        onClick={() => {
          setRecipient(null)
          setPickOpen(true)
        }}
      >
        <Plus className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
        Pesan baru
      </Button>

      <SelectRecipientDialog
        open={pickOpen}
        devices={devices}
        initialDeviceId={initialDeviceId}
        onClose={() => setPickOpen(false)}
        onOpenChat={(conversation) => {
          setPickOpen(false)
          onOpenChat(conversation)
        }}
        onComposeNew={(next) => {
          setPickOpen(false)
          setRecipient(next)
        }}
      />

      <ComposeMessageDialog
        open={!!recipient}
        devices={devices}
        recipient={recipient}
        onClose={() => setRecipient(null)}
        onBack={() => {
          setRecipient(null)
          setPickOpen(true)
        }}
        onSent={(conversationId, deviceId) => {
          setRecipient(null)
          onSent(conversationId, deviceId)
        }}
        onError={onError}
      />
    </>
  )
}

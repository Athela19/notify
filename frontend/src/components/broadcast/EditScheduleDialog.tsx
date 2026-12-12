import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import Button from '../ui/Button.tsx'
import DateTimePicker from '../ui/DateTimePicker.tsx'
import Dialog from '../ui/Dialog.tsx'
import Textarea from '../ui/Textarea.tsx'
import { useFormatDateTime, useTenantTimezone } from '../../hooks/useMe.ts'
import { utcToZonedInput, zonedInputToUTC } from '../../lib/scheduleTime.ts'
import type { Broadcast, UpdateBroadcastScheduleInput } from '../../types/broadcast.ts'

type Props = {
  open: boolean
  broadcast: Broadcast | null
  loading?: boolean
  onClose: () => void
  onSubmit: (input: UpdateBroadcastScheduleInput) => void
}

export default function EditScheduleDialog({ open, broadcast, loading, onClose, onSubmit }: Props) {
  const timeZone = useTenantTimezone()
  const formatDateTime = useFormatDateTime()
  const [scheduleRaw, setScheduleRaw] = useState('')
  const [text, setText] = useState('')
  const [touched, setTouched] = useState(false)

  useEffect(() => {
    if (open && broadcast) {
      setScheduleRaw(broadcast.scheduled_at ? utcToZonedInput(broadcast.scheduled_at, timeZone) : '')
      setText(broadcast.content?.text ?? '')
      setTouched(false)
    }
  }, [open, broadcast, timeZone])

  if (!broadcast) {
    return null
  }

  const scheduledISO = scheduleRaw ? zonedInputToUTC(scheduleRaw, timeZone) : null
  const scheduleError = (() => {
    if (!scheduledISO) {
      return 'Jadwal tidak valid.'
    }
    const at = new Date(scheduledISO).getTime()
    const now = Date.now()
    if (at <= now + 60_000) {
      return 'Jadwal minimal 1 menit dari sekarang.'
    }
    if (at > now + 366 * 24 * 60 * 60 * 1000) {
      return 'Jadwal maksimal 1 tahun ke depan.'
    }
    return undefined
  })()

  function submit(event: FormEvent) {
    event.preventDefault()
    setTouched(true)
    if (scheduleError || !scheduledISO) {
      return
    }
    onSubmit({ scheduled_at: scheduledISO, text: text.trim() })
  }

  return (
    <Dialog open={open} title="Ubah jadwal" onClose={onClose}>
      <form className="space-y-4" onSubmit={submit} noValidate>
        <DateTimePicker
          label="Tanggal dan waktu"
          value={scheduleRaw}
          onChange={setScheduleRaw}
          timeZone={timeZone}
          error={touched ? scheduleError : undefined}
          hint={
            scheduledISO && !scheduleError
              ? `Akan dikirim ${formatDateTime(scheduledISO)}${timeZone ? ` (${timeZone})` : ''}`
              : timeZone
                ? `Zona waktu: ${timeZone}`
                : undefined
          }
        />
        <Textarea
          label="Pesan"
          value={text}
          onChange={(event) => setText(event.target.value)}
          rows={5}
          placeholder="Isi pesan"
        />
        <div className="flex justify-end gap-2 pt-1">
          <Button type="button" variant="outline" onClick={onClose} disabled={loading}>
            Batal
          </Button>
          <Button type="submit" loading={loading}>
            Simpan
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

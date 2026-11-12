import { useEffect, useMemo, useState } from 'react'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import type { Device } from '../../types/device.ts'

type Props = {
  open: boolean
  devices: Device[]
  loading?: boolean
  onClose: () => void
  onSubmit: (input: {
    device_id: string
    name: string
    text: string
    recipients: string[]
    file?: File | null
    csv?: File | null
  }) => void
}

function splitRecipients(raw: string): string[] {
  return raw
    .split(/[\n,;]+/)
    .map((s) => s.trim())
    .filter(Boolean)
}

export default function CreateBroadcastDialog({ open, devices, loading, onClose, onSubmit }: Props) {
  const [deviceId, setDeviceId] = useState('')
  const [name, setName] = useState('')
  const [text, setText] = useState('')
  const [recipientsRaw, setRecipientsRaw] = useState('')
  const [file, setFile] = useState<File | null>(null)
  const [csv, setCsv] = useState<File | null>(null)

  useEffect(() => {
    if (!open) {
      return
    }
    setDeviceId(devices.find((d) => d.status === 'connected')?.id ?? devices[0]?.id ?? '')
    setName('')
    setText('')
    setRecipientsRaw('')
    setFile(null)
    setCsv(null)
  }, [open, devices])

  const recipients = useMemo(() => splitRecipients(recipientsRaw), [recipientsRaw])
  const canSubmit =
    !!deviceId && (!!text.trim() || !!file) && (recipients.length > 0 || !!csv) && !loading

  return (
    <Dialog
      open={open}
      title="Tambah broadcast"
      description="Kirim satu konten ke banyak nomor. Maksimal 500 penerima."
      onClose={onClose}
    >
      <form
        className="space-y-4"
        onSubmit={(event) => {
          event.preventDefault()
          if (!canSubmit) {
            return
          }
          onSubmit({
            device_id: deviceId,
            name: name.trim(),
            text: text.trim(),
            recipients,
            file,
            csv,
          })
        }}
      >
        <label className="block space-y-1.5">
          <span className="text-sm font-medium text-neutral-700">Device</span>
          <select
            value={deviceId}
            onChange={(e) => setDeviceId(e.target.value)}
            className="h-10 w-full rounded-md border border-neutral-200 bg-white px-3 text-sm"
          >
            <option value="">Pilih device</option>
            {devices.map((d) => (
              <option key={d.id} value={d.id}>
                {d.name} ({d.status})
              </option>
            ))}
          </select>
        </label>

        <label className="block space-y-1.5">
          <span className="text-sm font-medium text-neutral-700">Nama (opsional)</span>
          <input
            value={name}
            onChange={(e) => setName(e.target.value)}
            placeholder="Promo Maret"
            className="h-10 w-full rounded-md border border-neutral-200 px-3 text-sm"
          />
        </label>

        <label className="block space-y-1.5">
          <span className="text-sm font-medium text-neutral-700">Teks / caption</span>
          <textarea
            value={text}
            onChange={(e) => setText(e.target.value)}
            rows={4}
            placeholder="Isi pesan (opsional jika ada file)"
            className="w-full rounded-md border border-neutral-200 px-3 py-2 text-sm"
          />
        </label>

        <label className="block space-y-1.5">
          <span className="text-sm font-medium text-neutral-700">Penerima</span>
          <textarea
            value={recipientsRaw}
            onChange={(e) => setRecipientsRaw(e.target.value)}
            rows={4}
            placeholder={'Satu nomor per baris\n0812…\n62813…'}
            className="w-full rounded-md border border-neutral-200 px-3 py-2 font-mono text-sm"
          />
          <p className="text-[12px] text-neutral-500">{recipients.length} nomor dari textarea</p>
        </label>

        <label className="block space-y-1.5">
          <span className="text-sm font-medium text-neutral-700">CSV (opsional)</span>
          <input
            type="file"
            accept=".csv,text/csv"
            onChange={(e) => setCsv(e.target.files?.[0] ?? null)}
            className="block w-full text-sm text-neutral-600 file:mr-3 file:rounded-md file:border-0 file:bg-neutral-100 file:px-3 file:py-2 file:text-sm file:font-medium file:text-neutral-700"
          />
          {csv && <p className="text-[13px] text-neutral-500">{csv.name}</p>}
        </label>

        <label className="block space-y-1.5">
          <span className="text-sm font-medium text-neutral-700">File lampiran (opsional)</span>
          <input
            type="file"
            onChange={(e) => setFile(e.target.files?.[0] ?? null)}
            className="block w-full text-sm text-neutral-600 file:mr-3 file:rounded-md file:border-0 file:bg-neutral-100 file:px-3 file:py-2 file:text-sm file:font-medium file:text-neutral-700"
          />
          {file && <p className="text-[13px] text-neutral-500">{file.name}</p>}
        </label>

        <div className="flex justify-end gap-2 pt-1">
          <Button type="button" variant="ghost" onClick={onClose} disabled={loading}>
            Batal
          </Button>
          <Button type="submit" loading={loading} disabled={!canSubmit}>
            Mulai broadcast
          </Button>
        </div>
      </form>
    </Dialog>
  )
}

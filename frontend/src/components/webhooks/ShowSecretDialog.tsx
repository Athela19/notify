import { Check, Copy } from 'lucide-react'
import { useEffect, useState } from 'react'
import Alert from '../ui/Alert.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'

type Props = {
  secret: string | null
  title?: string
  description?: string
  onClose: () => void
}

export default function ShowSecretDialog({
  secret,
  title = 'Secret endpoint',
  description = 'Simpan secret ini untuk memverifikasi signature webhook.',
  onClose,
}: Props) {
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (secret) {
      setCopied(false)
    }
  }, [secret])

  if (!secret) {
    return null
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(secret!)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1500)
    } catch {
      /* ignore */
    }
  }

  return (
    <Dialog open title={title} description={description} onClose={onClose} className="max-w-lg">
      <div className="space-y-4">
        <Alert tone="warning" title="Secret hanya tampil sekali">
          Salin dan simpan sekarang. Secret tidak dapat ditampilkan lagi. Bila hilang, lakukan
          rotasi dan perbarui verifikasi di server Anda.
        </Alert>

        <Input
          label="Webhook secret"
          value={secret}
          readOnly
          className="font-mono text-[13px]"
          onFocus={(event) => event.currentTarget.select()}
        />

        <div className="flex justify-end gap-2">
          <Button variant="outline" onClick={copy}>
            {copied ? (
              <Check className="h-4 w-4" strokeWidth={2} aria-hidden="true" />
            ) : (
              <Copy className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            )}
            {copied ? 'Tersalin' : 'Salin'}
          </Button>
          <Button onClick={onClose}>Selesai</Button>
        </div>
      </div>
    </Dialog>
  )
}

import { Check, Copy } from 'lucide-react'
import { useEffect, useState } from 'react'
import Alert from '../ui/Alert.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import Input from '../ui/Input.tsx'
import type { ApiKeyCreateResult } from '../../types/apikey.ts'

type Props = {
  result: ApiKeyCreateResult | null
  onClose: () => void
}

export default function ShowKeyDialog({ result, onClose }: Props) {
  const [copied, setCopied] = useState(false)

  useEffect(() => {
    if (result) {
      setCopied(false)
    }
  }, [result])

  if (!result) {
    return null
  }

  async function copy() {
    try {
      await navigator.clipboard.writeText(result!.key)
      setCopied(true)
      window.setTimeout(() => setCopied(false), 1500)
    } catch {
      /* ignore */
    }
  }

  return (
    <Dialog
      open
      title="API key dibuat"
      description={`Key “${result.api_key.name}” siap dipakai.`}
      onClose={onClose}
      className="max-w-lg"
    >
      <div className="space-y-4">
        <Alert tone="warning" title="Key tidak dapat ditampilkan lagi">
          Salin dan simpan secret ini sekarang. Setelah dialog ditutup, secret tidak bisa
          ditampilkan kembali.
        </Alert>

        <Input
          label="API key"
          value={result.key}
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

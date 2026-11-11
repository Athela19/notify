import { useQuery } from '@tanstack/react-query'
import { AlertCircle, Inbox, MessageSquare, Send, Smartphone } from 'lucide-react'
import Badge from '../components/ui/Badge.tsx'
import Card from '../components/ui/Card.tsx'
import { apiRequest } from '../services/http.ts'

type Health = { status: string }

const stats = [
  { label: 'Total Messages', icon: MessageSquare },
  { label: 'Sent Messages', icon: Send },
  { label: 'Received Messages', icon: Inbox },
  { label: 'Failed Messages', icon: AlertCircle },
  { label: 'Connected Devices', icon: Smartphone },
]

export default function Overview() {
  const health = useQuery({
    queryKey: ['health'],
    queryFn: () => apiRequest<Health>('/health/live'),
    refetchInterval: 30_000,
  })

  const tone = health.isSuccess ? 'success' : health.isError ? 'error' : 'neutral'
  const statusLabel = health.isSuccess ? 'Online' : health.isError ? 'Offline' : 'Memeriksa'

  return (
    <section className="space-y-6">
      <header className="flex flex-wrap items-start justify-between gap-3">
        <div className="space-y-1">
          <h1 className="text-[28px] font-bold leading-9 text-neutral-900">Overview</h1>
          <p className="text-sm text-neutral-500">Pantau aktivitas pengiriman WhatsApp Anda.</p>
        </div>
        <div className="flex items-center gap-2 rounded-md border border-neutral-200 bg-white px-3 py-2">
          <span className="text-[13px] text-neutral-500">Status API</span>
          <Badge tone={tone}>
            <span
              className={[
                'h-1.5 w-1.5 rounded-full',
                health.isSuccess ? 'bg-success' : health.isError ? 'bg-danger' : 'bg-neutral-400',
              ].join(' ')}
              aria-hidden="true"
            />
            {statusLabel}
          </Badge>
        </div>
      </header>

      {health.isError && (
        <div className="rounded-md border border-red-200 bg-danger-bg p-3 text-sm text-danger">
          API tidak dapat dihubungi. Periksa koneksi lalu coba lagi.
        </div>
      )}

      <div className="grid gap-4 sm:grid-cols-2 xl:grid-cols-5">
        {stats.map((item) => (
          <Card key={item.label} className="p-5">
            <div className="flex items-start justify-between gap-3">
              <p className="text-[13px] font-medium text-neutral-500">{item.label}</p>
              <item.icon className="h-[18px] w-[18px] text-neutral-400" strokeWidth={1.75} aria-hidden="true" />
            </div>
            <p className="tabular mt-3 text-2xl font-semibold text-neutral-900">—</p>
            <p className="mt-1 text-xs text-neutral-400">Belum ada data</p>
          </Card>
        ))}
      </div>

      <Card className="p-0">
        <div className="border-b border-neutral-200 px-5 py-4">
          <h2 className="text-[18px] font-semibold leading-[26px] text-neutral-900">Aktivitas terbaru</h2>
          <p className="text-[13px] text-neutral-500">Perubahan perangkat dan status pengiriman pesan.</p>
        </div>
        <div className="flex flex-col items-center justify-center gap-2 px-5 py-12 text-center">
          <MessageSquare className="h-8 w-8 text-neutral-300" strokeWidth={1.5} aria-hidden="true" />
          <p className="text-sm font-medium text-neutral-700">Belum ada aktivitas</p>
          <p className="max-w-sm text-[13px] leading-5 text-neutral-500">
            Aktivitas akan muncul setelah perangkat WhatsApp terhubung dan pesan mulai dikirim.
          </p>
        </div>
      </Card>
    </section>
  )
}

import { useEffect, useMemo, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import MessageDetailDialog from '../components/messages/MessageDetailDialog.tsx'
import MessageHistory, {
  type MessageHistoryFilters,
} from '../components/messages/MessageHistory.tsx'
import NewMessageButton from '../components/messages/NewMessageButton.tsx'
import FeedbackDialog from '../components/ui/FeedbackDialog.tsx'
import FilterSelect from '../components/ui/FilterSelect.tsx'
import ListToolbar from '../components/ui/ListToolbar.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import SearchInput from '../components/ui/SearchInput.tsx'
import { useDevices } from '../hooks/useDevices.ts'

const statusOptions = [
  { value: '', label: 'Semua status' },
  { value: 'queued', label: 'Antre' },
  { value: 'processing', label: 'Diproses' },
  { value: 'sent', label: 'Terkirim' },
  { value: 'delivered', label: 'Diterima' },
  { value: 'read', label: 'Dibaca' },
  { value: 'failed', label: 'Gagal' },
  { value: 'received', label: 'Masuk' },
]

const directionOptions = [
  { value: '', label: 'Semua arah' },
  { value: 'outbound', label: 'Keluar' },
  { value: 'inbound', label: 'Masuk' },
]

const rangeOptions = [
  { value: '7', label: '7 hari terakhir' },
  { value: '30', label: '30 hari terakhir' },
  { value: '90', label: '90 hari terakhir' },
  { value: 'all', label: 'Semua waktu' },
]

export default function MessageHistoryPage() {
  const navigate = useNavigate()
  const [detailId, setDetailId] = useState<string | null>(null)
  const [feedback, setFeedback] = useState<{ title: string; message: string } | null>(null)
  const [qInput, setQInput] = useState('')
  const [q, setQ] = useState('')
  const [deviceId, setDeviceId] = useState('')
  const [status, setStatus] = useState('')
  const [direction, setDirection] = useState('')
  const [range, setRange] = useState('30')
  const [page, setPage] = useState(1)
  const devices = useDevices({ per_page: 50, page: 1 })

  useEffect(() => {
    const timer = window.setTimeout(() => {
      setQ(qInput.trim())
      setPage(1)
    }, 300)
    return () => window.clearTimeout(timer)
  }, [qInput])

  const from = useMemo(() => {
    if (range === 'all') {
      return undefined
    }
    return new Date(Date.now() - Number(range) * 86_400_000).toISOString()
  }, [range])

  const filters: MessageHistoryFilters = { q, deviceId, status, direction, from }

  return (
    <section className="flex h-[calc(100vh-7rem)] flex-col gap-4">
      <PageHeader
        title="Riwayat Pesan"
        actions={
          <NewMessageButton
            devices={devices.data?.devices ?? []}
            onOpenChat={(conversation) =>
              navigate('/messages', {
                state: { conversationId: conversation.id, deviceId: conversation.device_id },
              })
            }
            onSent={(conversationId, deviceId) =>
              navigate('/messages', { state: { conversationId, deviceId } })
            }
            onError={(message) => setFeedback({ title: 'Gagal mengirim', message })}
            className="h-10 shrink-0 self-start sm:self-auto"
          />
        }
        filters={
          <ListToolbar variant="header">
            <SearchInput
              label="Cari pesan"
              value={qInput}
              onChange={(event) => setQInput(event.target.value)}
              placeholder="Cari nomor atau isi pesan…"
            />
            <FilterSelect
              label="Filter device"
              value={deviceId}
              onValueChange={(next) => {
                setDeviceId(next)
                setPage(1)
              }}
              options={[
                { value: '', label: 'Semua device' },
                ...(devices.data?.devices ?? []).map((device) => ({
                  value: device.id,
                  label: device.name,
                })),
              ]}
            />
            <FilterSelect
              label="Filter status"
              value={status}
              onValueChange={(next) => {
                setStatus(next)
                setPage(1)
              }}
              options={statusOptions}
            />
            <FilterSelect
              label="Filter arah"
              value={direction}
              onValueChange={(next) => {
                setDirection(next)
                setPage(1)
              }}
              options={directionOptions}
            />
            <FilterSelect
              label="Rentang waktu"
              value={range}
              onValueChange={(next) => {
                setRange(next)
                setPage(1)
              }}
              options={rangeOptions}
            />
          </ListToolbar>
        }
      />

      <MessageHistory
        filters={filters}
        page={page}
        onPageChange={setPage}
        onOpenMessage={setDetailId}
      />

      <MessageDetailDialog messageId={detailId} onClose={() => setDetailId(null)} />

      {feedback && (
        <FeedbackDialog
          open
          title={feedback.title}
          message={feedback.message}
          tone="error"
          onClose={() => setFeedback(null)}
        />
      )}
    </section>
  )
}

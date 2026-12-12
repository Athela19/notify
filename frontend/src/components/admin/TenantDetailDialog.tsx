import DetailDialog from '../ui/DetailDialog.tsx'
import DetailRow from '../ui/DetailRow.tsx'
import ListErrorState from '../ui/ListErrorState.tsx'
import StatusBadge from '../ui/StatusBadge.tsx'
import { useAdminTenant } from '../../hooks/useAdmin.ts'
import { useFormatDateTime } from '../../hooks/useMe.ts'
import type { StatusTone } from '../../lib/status.ts'

const numberFmt = new Intl.NumberFormat('id-ID')
function formatCount(value: number | undefined): string {
  return value == null ? '—' : numberFmt.format(value)
}

type Props = {
  tenantId: string | null
  onClose: () => void
}

export default function TenantDetailDialog({ tenantId, onClose }: Props) {
  const formatDateTime = useFormatDateTime()
  const query = useAdminTenant(tenantId ?? '')

  const tenant = query.data?.tenant
  const limits = query.data?.limits
  const tone: StatusTone = tenant?.status === 'active' ? 'success' : 'error'

  return (
    <DetailDialog
      open={!!tenantId}
      title="Detail tenant"
      onClose={onClose}
      className="max-w-2xl"
      loading={query.isLoading}
      error={
        query.isError ? (
          <ListErrorState message="Gagal memuat. Coba lagi." onRetry={() => void query.refetch()} />
        ) : undefined
      }
    >
      {tenant && (
        <div className="space-y-5">
          <dl className="space-y-4">
            <DetailRow label="Nama">{tenant.name}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Status">
              <StatusBadge tone={tone}>{tenant.status === 'active' ? 'Aktif' : 'Ditangguhkan'}</StatusBadge>
            </DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Zona waktu">{tenant.timezone}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Kode negara">+{tenant.default_country_code}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Perangkat">{formatCount(tenant.device_count)}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Pengguna">{formatCount(tenant.user_count)}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Keluar hari ini">{formatCount(tenant.outbound_today)}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Masuk hari ini">{formatCount(tenant.inbound_today)}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Terkirim bulan ini">
              {limits
                ? `Rp${numberFmt.format(tenant.outbound_successful_this_month * limits.price_per_message_idr)} (${formatCount(tenant.outbound_successful_this_month)} pesan)`
                : formatCount(tenant.outbound_successful_this_month)}
            </DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Dibuat">{formatDateTime(tenant.created_at)}</DetailRow>
            <hr className="border-neutral-200" />
            <DetailRow label="Diubah">{formatDateTime(tenant.updated_at)}</DetailRow>
          </dl>
        </div>
      )}
    </DetailDialog>
  )
}

import { useMutation, useQuery, useQueryClient } from '@tanstack/react-query'
import { LogOut, Monitor } from 'lucide-react'
import { useEffect, useState } from 'react'
import { useNavigate } from 'react-router-dom'
import Badge from '../ui/Badge.tsx'
import Button from '../ui/Button.tsx'
import Dialog from '../ui/Dialog.tsx'
import ListEmptyState from '../ui/ListEmptyState.tsx'
import ListErrorState from '../ui/ListErrorState.tsx'
import ResponsiveDataList from '../ui/ResponsiveDataList.tsx'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'
import SectionHeader from '../ui/SectionHeader.tsx'
import { useToast } from '../ui/Toast.tsx'
import { authKeys, useFormatDateTime } from '../../hooks/useMe.ts'
import { errorMessage } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'
import type { SessionInfo } from '../../types/auth.ts'

const gridCols = 'grid grid-cols-[minmax(0,1fr)_minmax(0,0.8fr)_3rem] gap-3'

const skeletonColumns = ['h-4 w-40', 'h-4 w-32', 'ml-auto h-8 w-8']

export default function SessionsCard() {
  const formatDateTime = useFormatDateTime()
  const queryClient = useQueryClient()
  const navigate = useNavigate()
  const toast = useToast()
  const [pending, setPending] = useState<SessionInfo | null>(null)

  const sessions = useQuery({
    queryKey: authKeys.sessions,
    queryFn: authApi.listSessions,
    staleTime: 30_000,
  })

  const revoke = useMutation({
    mutationFn: (id: string) => authApi.revokeSession(id),
    onSuccess: (_, id) => {
      const target = sessions.data?.find((session) => session.id === id)
      setPending(null)
      queryClient.invalidateQueries({ queryKey: authKeys.sessions })
      if (target?.current) {
        queryClient.removeQueries({ queryKey: authKeys.me })
        navigate('/login', { replace: true })
      } else {
        toast.push({ title: 'Sesi dicabut', tone: 'success' })
      }
    },
    onError: (err) =>
      toast.push({ title: 'Gagal mencabut sesi', message: errorMessage(err), tone: 'error' }),
  })

  const rows = sessions.data ?? []

  useEffect(() => {
    if (sessions.isError) {
      toast.push({
        title: 'Gagal memuat sesi',
        message: errorMessage(sessions.error),
        tone: 'error',
      })
    }
  }, [sessions.isError, sessions.error, toast])

  return (
    <>
      <div className="space-y-4">
        <SectionHeader
          title="Sesi aktif"
          description="Perangkat yang saat ini masih masuk ke akun Anda."
        />
        <ResponsiveDataList
          items={rows}
          itemKey={(session) => session.id}
          columns={[
            { label: 'Perangkat' },
            { label: 'Terakhir dipakai' },
            { label: <span className="sr-only">Aksi</span>, className: 'text-right' },
          ]}
          gridCols={gridCols}
          skeletonColumns={skeletonColumns}
          loading={sessions.isLoading}
          busy={sessions.isLoading}
          empty={
            sessions.isSuccess && rows.length === 0 ? (
              <ListEmptyState
                icon={Monitor}
                entity="sesi aktif"
                hasFilter={false}
                onReset={() => {}}
                description="Sesi akan muncul di sini setelah Anda masuk dari perangkat lain."
              />
            ) : null
          }
          error={
            sessions.isError ? (
              <ListErrorState onRetry={() => void sessions.refetch()} />
            ) : undefined
          }
          ariaLabel="Daftar sesi aktif"
          renderRow={(session) => (
            <>
              <div className="min-w-0" role="cell">
                <div className="flex flex-wrap items-center gap-2">
                  <span className="truncate font-medium text-neutral-900">
                    {deviceLabel(session.user_agent)}
                  </span>
                  {session.current && <Badge tone="success">Sesi ini</Badge>}
                </div>
                <p className="mt-0.5 truncate text-[0.75rem] text-neutral-500">
                  {session.ip || 'IP tidak tersedia'}
                </p>
              </div>
              <div className="min-w-0 text-[0.8125rem] text-neutral-600" role="cell">
                <p className="truncate">{formatDateTime(session.last_used_at)}</p>
                <p className="truncate text-[0.75rem] text-neutral-400">
                  Masuk {formatDateTime(session.created_at)}
                </p>
              </div>
              <span className="flex justify-end" role="cell">
                <RowActionsMenu
                  label={`Aksi untuk sesi ${deviceLabel(session.user_agent)}`}
                  items={[
                    {
                      label: 'Cabut sesi',
                      icon: LogOut,
                      danger: true,
                      onSelect: () => setPending(session),
                    },
                  ]}
                />
              </span>
            </>
          )}
          renderCard={(session) => (
            <>
              <div className="flex items-start justify-between gap-3">
                <div className="min-w-0">
                  <div className="flex flex-wrap items-center gap-2">
                    <p className="truncate font-semibold text-neutral-900">
                      {deviceLabel(session.user_agent)}
                    </p>
                    {session.current && <Badge tone="success">Sesi ini</Badge>}
                  </div>
                  <p className="mt-0.5 text-[0.8125rem] text-neutral-500">
                    {session.ip || 'IP tidak tersedia'}
                  </p>
                </div>
                <RowActionsMenu
                  label={`Aksi untuk sesi ${deviceLabel(session.user_agent)}`}
                  items={[
                    {
                      label: 'Cabut sesi',
                      icon: LogOut,
                      danger: true,
                      onSelect: () => setPending(session),
                    },
                  ]}
                />
              </div>
              <div className="text-[0.8125rem] text-neutral-600">
                <p>Terakhir dipakai {formatDateTime(session.last_used_at)}</p>
                <p className="text-[0.75rem] text-neutral-400">
                  Masuk {formatDateTime(session.created_at)}
                </p>
              </div>
            </>
          )}
        />
      </div>

      <Dialog
        open={pending !== null}
        title="Cabut sesi ini?"
        description="Perangkat ini akan langsung keluar dan harus masuk kembali untuk memakai akun."
        onClose={() => {
          if (!revoke.isPending) {
            setPending(null)
            revoke.reset()
          }
        }}
      >
        <div className="space-y-4">
          {pending && (
            <div className="rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2.5 text-sm text-neutral-700">
              <p className="font-medium text-neutral-900">{deviceLabel(pending.user_agent)}</p>
              <p className="text-[0.8125rem] text-neutral-500">
                {pending.ip || 'IP tidak tersedia'} · Masuk {formatDateTime(pending.created_at)}
              </p>
            </div>
          )}
          <div className="flex justify-end gap-2">
            <Button
              variant="outline"
              onClick={() => {
                setPending(null)
                revoke.reset()
              }}
              disabled={revoke.isPending}
            >
              Batal
            </Button>
            <Button
              variant="destructive"
              loading={revoke.isPending}
              onClick={() => pending && revoke.mutate(pending.id)}
            >
              Cabut sesi
            </Button>
          </div>
        </div>
      </Dialog>
    </>
  )
}

function deviceLabel(userAgent: string): string {
  if (!userAgent.trim()) {
    return 'Perangkat tidak dikenal'
  }

  const browser =
    /Edg\//.test(userAgent)
      ? 'Microsoft Edge'
      : /OPR\//.test(userAgent)
        ? 'Opera'
        : /Firefox\//.test(userAgent)
          ? 'Firefox'
          : /Chrome\//.test(userAgent)
            ? 'Chrome'
            : /Safari\//.test(userAgent)
              ? 'Safari'
              : ''

  const os = /Windows/.test(userAgent)
    ? 'Windows'
    : /Android/.test(userAgent)
      ? 'Android'
      : /iPhone|iPad|iPod/.test(userAgent)
        ? 'iOS'
        : /Mac OS X/.test(userAgent)
          ? 'macOS'
          : /Linux/.test(userAgent)
            ? 'Linux'
            : ''

  return [browser, os].filter(Boolean).join(' · ') || userAgent.slice(0, 80)
}

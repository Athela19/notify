import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import Alert from '../components/ui/Alert.tsx'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import Input from '../components/ui/Input.tsx'
import Skeleton from '../components/ui/Skeleton.tsx'
import { authKeys, useMe } from '../hooks/useMe.ts'
import { errorMessage, fieldErrors } from '../lib/errors.ts'
import { authApi } from '../services/auth.ts'
import type { SessionData, User } from '../types/auth.ts'

export default function Settings() {
  const { data, isLoading } = useMe()

  if (isLoading && !data) {
    return (
      <section className="max-w-3xl space-y-6">
        <header>
          <h1 className="text-[28px] font-bold leading-9 text-neutral-900">Settings</h1>
        </header>
        <Card className="space-y-4 p-6">
          <Skeleton className="h-5 w-40" />
          <Skeleton className="h-4 w-64" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </Card>
        <Card className="space-y-4 p-6">
          <Skeleton className="h-5 w-32" />
          <Skeleton className="h-10 w-full" />
        </Card>
      </section>
    )
  }

  if (!data) {
    return null
  }

  return (
    <section className="max-w-3xl space-y-6">
      <header>
        <h1 className="text-[28px] font-bold leading-9 text-neutral-900">Settings</h1>
      </header>

      <ProfileSection user={data.user} />
      <EmailSection user={data.user} />
      <PasswordSection />
      <WorkspaceSection data={data} />
    </section>
  )
}

function useRefreshUser() {
  const queryClient = useQueryClient()
  return () => queryClient.invalidateQueries({ queryKey: authKeys.me })
}

function SectionHeader({ title, description }: { title: string; description: string }) {
  return (
    <div className="mb-5 space-y-1">
      <h2 className="text-[18px] font-semibold leading-[26px] text-neutral-900">{title}</h2>
      <p className="text-[13px] leading-5 text-neutral-500">{description}</p>
    </div>
  )
}

function ProfileSection({ user }: { user: User }) {
  const [name, setName] = useState(user.name)
  const refreshUser = useRefreshUser()

  useEffect(() => {
    setName(user.name)
  }, [user.name])

  const save = useMutation({
    mutationFn: () => authApi.updateProfile({ name }),
    onSuccess: () => refreshUser(),
  })
  const fields = fieldErrors(save.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    save.mutate()
  }

  return (
    <Card>
      <SectionHeader title="Profil" description="Nama ini tampil pada dashboard dan email notifikasi." />
      <form onSubmit={submit} className="space-y-4" noValidate>
        {save.isSuccess && <Alert tone="success">{save.data.message}</Alert>}
        {save.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(save.error)}</Alert>
        )}

        <div className="grid gap-4 sm:grid-cols-2">
          <Input
            label="Nama"
            name="name"
            autoComplete="name"
            value={name}
            onChange={(event) => setName(event.target.value)}
            error={fields.name}
            required
          />
          <Input label="Email" value={user.email} readOnly />
        </div>

        <div className="flex justify-end">
          <Button type="submit" loading={save.isPending} disabled={!name.trim()}>
            Simpan profil
          </Button>
        </div>
      </form>
    </Card>
  )
}

function EmailSection({ user }: { user: User }) {
  const [newEmail, setNewEmail] = useState('')
  const [password, setPassword] = useState('')
  const navigate = useNavigate()
  const refreshUser = useRefreshUser()

  const change = useMutation({
    mutationFn: () =>
      authApi.updateProfile({ new_email: newEmail, current_password: password }),
    onSuccess: (data) => {
      refreshUser()
      if (data.email_change_pending) {
        navigate(`/verify-email?email=${encodeURIComponent(data.user.pending_email ?? newEmail)}`, {
          state: { next: '/settings' },
        })
      }
    },
  })
  const fields = fieldErrors(change.error)
  const pending = user.pending_email

  return (
    <Card>
      <SectionHeader
        title="Email"
        description="Email baru baru aktif setelah kode verifikasi dikonfirmasi."
      />

      <div className="mb-4 flex flex-wrap items-center gap-2 rounded-md border border-neutral-200 bg-neutral-50 px-3 py-2.5">
        <span className="text-sm text-neutral-700">{user.email}</span>
        {user.email_verified_at ? (
          <Badge tone="success">Terverifikasi</Badge>
        ) : (
          <Badge tone="warning">Belum terverifikasi</Badge>
        )}
        {pending && <Badge tone="info">Menunggu verifikasi: {pending}</Badge>}
      </div>

      <form
        onSubmit={(event) => {
          event.preventDefault()
          change.mutate()
        }}
        className="space-y-4"
        noValidate
      >
        {change.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(change.error)}</Alert>
        )}

        <div className="grid gap-4 sm:grid-cols-2">
          <Input
            label="Email baru"
            type="email"
            name="new_email"
            autoComplete="email"
            placeholder="nama@email.com"
            value={newEmail}
            onChange={(event) => setNewEmail(event.target.value)}
            error={fields.new_email}
            required
          />
          <Input
            label="Password saat ini"
            type="password"
            name="current_password"
            autoComplete="current-password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            error={fields.current_password}
            reveal
            required
          />
        </div>

        <div className="flex justify-end">
          <Button
            type="submit"
            variant="outline"
            loading={change.isPending}
            disabled={!newEmail.trim() || !password}
          >
            Kirim kode verifikasi
          </Button>
        </div>
      </form>
    </Card>
  )
}

function PasswordSection() {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [confirm, setConfirm] = useState('')
  const [mismatch, setMismatch] = useState('')

  const change = useMutation({
    mutationFn: () =>
      authApi.updateProfile({ current_password: current, new_password: next }),
    onSuccess: () => {
      setCurrent('')
      setNext('')
      setConfirm('')
    },
  })
  const fields = fieldErrors(change.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (next !== confirm) {
      setMismatch('Konfirmasi password tidak sama.')
      return
    }
    setMismatch('')
    change.mutate()
  }

  return (
    <Card>
      <SectionHeader
        title="Password"
        description="Setelah password diubah, semua sesi lain otomatis dikeluarkan."
      />
      <form onSubmit={submit} className="space-y-4" noValidate>
        {change.isSuccess && <Alert tone="success">{change.data.message}</Alert>}
        {change.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(change.error)}</Alert>
        )}

        <Input
          label="Password saat ini"
          type="password"
          name="current_password"
          autoComplete="current-password"
          value={current}
          onChange={(event) => setCurrent(event.target.value)}
          error={fields.current_password}
          reveal
          required
        />
        <div className="grid gap-4 sm:grid-cols-2">
          <Input
            label="Password baru"
            type="password"
            name="new_password"
            autoComplete="new-password"
            value={next}
            onChange={(event) => setNext(event.target.value)}
            error={fields.new_password}
            reveal
            required
          />
          <Input
            label="Konfirmasi password baru"
            type="password"
            name="confirm_password"
            autoComplete="new-password"
            value={confirm}
            onChange={(event) => setConfirm(event.target.value)}
            error={mismatch}
            reveal
            required
          />
        </div>

        <div className="flex justify-end">
          <Button
            type="submit"
            variant="outline"
            loading={change.isPending}
            disabled={!current || !next || !confirm}
          >
            Simpan password
          </Button>
        </div>
      </form>
    </Card>
  )
}

function WorkspaceSection({ data }: { data: SessionData }) {
  return (
    <Card>
      <SectionHeader title="Workspace" description="Informasi tenant tempat akun Anda terdaftar." />
      <dl className="grid gap-4 text-sm sm:grid-cols-3">
        <div>
          <dt className="text-[13px] text-neutral-500">Nama</dt>
          <dd className="mt-0.5 font-medium text-neutral-800">{data.tenant.name}</dd>
        </div>
        <div>
          <dt className="text-[13px] text-neutral-500">Zona waktu</dt>
          <dd className="mt-0.5 font-medium text-neutral-800">{data.tenant.timezone}</dd>
        </div>
        <div>
          <dt className="text-[13px] text-neutral-500">Status</dt>
          <dd className="mt-1">
            <Badge tone={data.tenant.status === 'active' ? 'success' : 'error'}>
              {data.tenant.status === 'active' ? 'Aktif' : 'Ditangguhkan'}
            </Badge>
          </dd>
        </div>
      </dl>
    </Card>
  )
}

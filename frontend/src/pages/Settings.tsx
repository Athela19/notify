import { useMutation, useQueryClient } from '@tanstack/react-query'

import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { useNavigate } from 'react-router-dom'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import Input from '../components/ui/Input.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import SectionHeader from '../components/ui/SectionHeader.tsx'
import Skeleton from '../components/ui/Skeleton.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import SessionsCard from '../components/settings/SessionsCard.tsx'
import WorkspaceForm from '../components/settings/WorkspaceForm.tsx'
import AuditCard from '../components/settings/AuditCard.tsx'
import { authKeys, useMe } from '../hooks/useMe.ts'

import { errorMessage, fieldErrors } from '../lib/errors.ts'
import { authApi } from '../services/auth.ts'
import type { User } from '../types/auth.ts'

export default function Settings() {
  const { data, isLoading } = useMe()

  if (isLoading && !data) {
    return (
      <section className="max-w-4xl space-y-6">
        <PageHeader title="Pengaturan" />
        <Card padding="lg" className="space-y-4">
          <Skeleton className="h-5 w-40" />
          <Skeleton className="h-4 w-64" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </Card>
        <Card padding="lg" className="space-y-4">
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
    <section className="max-w-4xl space-y-6">
      <PageHeader title="Pengaturan" />

      <Card>
        <SectionHeader
          title="Profil"
          description="Profil akun, keamanan, dan pengaturan workspace."
          className="mb-6"
        />
        <div className="space-y-6">
          <ProfileSection user={data.user} />
          <EmailSection user={data.user} />
          <PasswordSection />
          <WorkspaceForm />
        </div>
      </Card>

      <SessionsCard />

      <Card>
        <SectionHeader
          title="Log"
          description="Jejak aksi penting di workspace, terbaru lebih dulu."
          className="mb-6"
        />
        <AuditCard />
      </Card>
    </section>
  )
}

function useRefreshUser() {
  const queryClient = useQueryClient()
  return () => queryClient.invalidateQueries({ queryKey: authKeys.me })
}

function ProfileSection({ user }: { user: User }) {
  const [name, setName] = useState(user.name)
  const refreshUser = useRefreshUser()
  const toast = useToast()

  useEffect(() => {
    setName(user.name)
  }, [user.name])

  const save = useMutation({
    mutationFn: () => authApi.updateProfile({ name }),
    onSuccess: (data) => {
      refreshUser()
      toast.push({ title: 'Profil diperbarui', message: data.message, tone: 'success' })
    },
    onError: (err) => {
      if (!Object.keys(fieldErrors(err)).length) {
        toast.push({ title: 'Gagal menyimpan', message: errorMessage(err), tone: 'error' })
      }
    },
  })
  const fields = fieldErrors(save.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    save.mutate()
  }

  return (
    <>
      <SectionHeader
        title="Nama"
        description="Nama ini tampil pada dashboard dan email notifikasi."
        className="mb-6"
      />
      <form onSubmit={submit} className="space-y-4" noValidate>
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
    </>
  )
}

function EmailSection({ user }: { user: User }) {
  const [newEmail, setNewEmail] = useState('')
  const [password, setPassword] = useState('')
  const navigate = useNavigate()
  const refreshUser = useRefreshUser()
  const toast = useToast()

  const change = useMutation({
    mutationFn: () =>
      authApi.updateProfile({ new_email: newEmail, current_password: password }),
    onSuccess: (data) => {
      refreshUser()
      if (data.email_change_pending) {
        toast.push({
          title: 'Kode verifikasi dikirim',
          message: 'Cek email baru Anda untuk menyelesaikan perubahan.',
          tone: 'info',
        })
        navigate(`/verify-email?email=${encodeURIComponent(data.user.pending_email ?? newEmail)}`, {
          state: { next: '/settings' },
        })
      } else {
        toast.push({ title: 'Email diperbarui', message: data.message, tone: 'success' })
      }
    },
    onError: (err) => {
      if (!Object.keys(fieldErrors(err)).length) {
        toast.push({ title: 'Gagal mengubah email', message: errorMessage(err), tone: 'error' })
      }
    },
  })
  const fields = fieldErrors(change.error)
  const pending = user.pending_email

  return (
    <>
      <SectionHeader
        title="Email"
        description="Email baru baru aktif setelah kode verifikasi dikonfirmasi."
        className="mb-6"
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
    </>
  )
}

function PasswordSection() {
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const [confirm, setConfirm] = useState('')
  const [mismatch, setMismatch] = useState('')
  const toast = useToast()

  const change = useMutation({
    mutationFn: () =>
      authApi.updateProfile({ current_password: current, new_password: next }),
    onSuccess: (data) => {
      setCurrent('')
      setNext('')
      setConfirm('')
      toast.push({ title: 'Password diperbarui', message: data.message, tone: 'success' })
    },
    onError: (err) => {
      if (!Object.keys(fieldErrors(err)).length) {
        toast.push({ title: 'Gagal mengubah password', message: errorMessage(err), tone: 'error' })
      }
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
        className="mb-6"
      />
      <form onSubmit={submit} className="space-y-4" noValidate>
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

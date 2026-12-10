import { useQueryClient } from '@tanstack/react-query'

import { useEffect, useState } from 'react'
import type { FormEvent, ReactNode } from 'react'
import { useNavigate } from 'react-router-dom'
import { Pencil } from 'lucide-react'
import Badge from '../components/ui/Badge.tsx'
import Button from '../components/ui/Button.tsx'
import Card from '../components/ui/Card.tsx'
import Dialog from '../components/ui/Dialog.tsx'
import Input from '../components/ui/Input.tsx'
import PageHeader from '../components/ui/PageHeader.tsx'
import SectionHeader from '../components/ui/SectionHeader.tsx'
import Select from '../components/ui/Select.tsx'
import Skeleton from '../components/ui/Skeleton.tsx'
import { useToast } from '../components/ui/Toast.tsx'
import { authKeys, useFormatDateTime, useMe } from '../hooks/useMe.ts'
import { useTenant, useUpdateTenant } from '../hooks/useTenant.ts'

import { errorMessage, fieldErrors } from '../lib/errors.ts'
import { authApi } from '../services/auth.ts'
import type { Tenant, UpdateProfileInput, User } from '../types/auth.ts'

const timezoneOptions = [
  'Asia/Jakarta',
  'Asia/Makassar',
  'Asia/Jayapura',
  'Asia/Singapore',
  'UTC',
].map((value) => ({ value, label: value }))

export default function Settings() {
  const { data, isLoading } = useMe()
  const tenant = useTenant()
  const [editing, setEditing] = useState(false)
  const formatDateTime = useFormatDateTime()

  if (isLoading && !data) {
    return (
      <section className="w-full space-y-6">
        <PageHeader title="Pengaturan" />
        <Card padding="lg" className="space-y-4">
          <Skeleton className="h-5 w-40" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
          <Skeleton className="h-12 w-full" />
        </Card>
      </section>
    )
  }

  if (!data) {
    return null
  }

  const user = data.user
  const workspace = tenant.data ?? data.tenant
  const close = () => setEditing(false)

  return (
    <section className="w-full space-y-6">
      <PageHeader title="Pengaturan" />

      <Card>
        <SectionHeader title="Profil" className="mb-4" />

        <div className="divide-y divide-neutral-100">
          <FieldRow label="Nama">
            <span className="font-medium text-neutral-900">{user.name}</span>
          </FieldRow>
          <FieldRow label="Email">
            <span className="flex flex-wrap items-center gap-2">
              <span className="font-medium text-neutral-900">{user.email}</span>
              {!user.email_verified_at && <Badge tone="warning">Belum terverifikasi</Badge>}
              {user.pending_email && (
                <Badge tone="info">Menunggu verifikasi: {user.pending_email}</Badge>
              )}
            </span>
          </FieldRow>
          <FieldRow label="Password">
            <span
              className="font-medium tracking-widest text-neutral-900"
              aria-label="Password tersimpan"
            >
              ••••••••
            </span>
          </FieldRow>
          <FieldRow label="Bergabung sejak">
            <span className="text-neutral-700">{formatDateTime(user.created_at)}</span>
          </FieldRow>
          <FieldRow label="Workspace">
            <span className="font-medium text-neutral-900">{workspace.name}</span>
          </FieldRow>
          <FieldRow label="Zona waktu">
            <span className="text-neutral-700">{workspace.timezone}</span>
          </FieldRow>
          <FieldRow label="Kode negara" className="border-b border-neutral-300">
            <span className="text-neutral-700">
              +{tenant.data?.default_country_code ?? '62'}
            </span>
          </FieldRow>
        </div>

        <div className="mt-4 flex justify-end">
          <Button onClick={() => setEditing(true)}>
            <Pencil className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />
            Edit
          </Button>
        </div>
      </Card>

      <Dialog open={editing} title="Edit profil" onClose={close}>
        <EditForm user={user} tenant={workspace} onDone={close} />
      </Dialog>
    </section>
  )
}

function FieldRow({
  label,
  className,
  children,
}: {
  label: string
  className?: string
  children: ReactNode
}) {
  return (
    <div className={className ? `py-3.5 ${className}` : 'py-3.5'}>
      <p className="text-sm text-neutral-500">{label}</p>
      <div className="mt-0.5 truncate text-[0.9375rem]">{children}</div>
    </div>
  )
}

function EditForm({ user, tenant, onDone }: { user: User; tenant: Tenant; onDone: () => void }) {
  const [name, setName] = useState(user.name)
  const [email, setEmail] = useState(user.email)
  const [newPassword, setNewPassword] = useState('')
  const [oldPassword, setOldPassword] = useState('')
  const [wsName, setWsName] = useState(tenant.name)
  const [timezone, setTimezone] = useState(tenant.timezone)
  const [country, setCountry] = useState(tenant.default_country_code ?? '62')
  const [oldPasswordError, setOldPasswordError] = useState('')
  const [profileFields, setProfileFields] = useState<Record<string, string>>({})
  const [wsFields, setWsFields] = useState<Record<string, string>>({})
  const [saving, setSaving] = useState(false)

  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const toast = useToast()
  const updateTenant = useUpdateTenant()

  useEffect(() => {
    setName(user.name)
    setEmail(user.email)
  }, [user.name, user.email])

  useEffect(() => {
    setWsName(tenant.name)
    setTimezone(tenant.timezone)
    setCountry(tenant.default_country_code ?? '62')
  }, [tenant.name, tenant.timezone, tenant.default_country_code])

  const emailChanged =
    email.trim() !== '' && email.trim().toLowerCase() !== user.email.toLowerCase()
  const passwordChanged = newPassword !== ''
  const nameChanged = name.trim() !== '' && name.trim() !== user.name
  const wsChanged =
    wsName.trim() !== tenant.name ||
    timezone !== tenant.timezone ||
    country !== (tenant.default_country_code ?? '62')
  const dirty = nameChanged || emailChanged || passwordChanged || wsChanged

  const options = timezoneOptions.some((option) => option.value === timezone)
    ? timezoneOptions
    : [{ value: timezone, label: timezone }, ...timezoneOptions]

  async function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setProfileFields({})
    setWsFields({})
    setOldPasswordError('')

    if ((emailChanged || passwordChanged) && !oldPassword) {
      setOldPasswordError('Password lama wajib diisi untuk mengganti email atau password.')
      return
    }

    setSaving(true)
    let message: string | undefined
    let emailPending = false

    try {
      if (nameChanged || emailChanged || passwordChanged) {
        const payload: UpdateProfileInput = {}
        if (nameChanged) payload.name = name.trim()
        if (emailChanged) {
          payload.new_email = email.trim()
          payload.current_password = oldPassword
        }
        if (passwordChanged) {
          payload.new_password = newPassword
          payload.current_password = oldPassword
        }
        const res = await authApi.updateProfile(payload)
        message = res.message
        emailPending = res.email_change_pending
        queryClient.invalidateQueries({ queryKey: authKeys.me })
        setNewPassword('')
        setOldPassword('')
      }
    } catch (err) {
      const fields = fieldErrors(err)
      if (Object.keys(fields).length) {
        setProfileFields(fields)
      } else {
        toast.push({ title: 'Gagal menyimpan', message: errorMessage(err), tone: 'error' })
      }
      setSaving(false)
      return
    }

    try {
      if (wsChanged) {
        await updateTenant.mutateAsync({
          name: wsName.trim(),
          timezone,
          default_country_code: country,
        })
      }
    } catch (err) {
      const fields = fieldErrors(err)
      if (Object.keys(fields).length) {
        setWsFields(fields)
      } else {
        toast.push({
          title: 'Gagal menyimpan workspace',
          message: errorMessage(err),
          tone: 'error',
        })
      }
      setSaving(false)
      return
    }

    setSaving(false)
    onDone()
    if (emailPending) {
      toast.push({
        title: 'Kode verifikasi dikirim',
        message: 'Cek email baru Anda untuk menyelesaikan perubahan.',
        tone: 'info',
      })
      navigate('/verify-email?email=' + encodeURIComponent(email.trim()), {
        state: { next: '/settings' },
      })
    } else if (message) {
      toast.push({ title: 'Profil diperbarui', message, tone: 'success' })
    } else {
      toast.push({ title: 'Workspace diperbarui', tone: 'success' })
    }
  }

  return (
    <form onSubmit={submit} className="space-y-4" noValidate>
      <Input
        label="Nama"
        name="name"
        autoComplete="name"
        value={name}
        onChange={(event) => setName(event.target.value)}
        error={profileFields.name}
        required
      />
      <Input
        label="Email"
        type="email"
        name="new_email"
        autoComplete="email"
        placeholder="nama@email.com"
        value={email}
        onChange={(event) => setEmail(event.target.value)}
        error={profileFields.new_email}
      />
      <Input
        label="Password baru"
        type="password"
        name="new_password"
        autoComplete="new-password"
        value={newPassword}
        onChange={(event) => setNewPassword(event.target.value)}
        error={profileFields.new_password}
        reveal
      />
      <Input
        label="Password lama"
        type="password"
        name="current_password"
        autoComplete="current-password"
        value={oldPassword}
        onChange={(event) => {
          setOldPassword(event.target.value)
          setOldPasswordError('')
        }}
        error={oldPasswordError || profileFields.current_password}
        reveal
      />
      <Input
        label="Nama workspace"
        name="workspace_name"
        value={wsName}
        onChange={(event) => setWsName(event.target.value)}
        error={wsFields.name}
        maxLength={80}
        required
      />
      <Select
        label="Zona waktu"
        options={options}
        value={timezone}
        onValueChange={setTimezone}
        error={wsFields.timezone}
      />
      <Input
        label="Kode negara"
        name="default_country_code"
        inputMode="numeric"
        value={country}
        onChange={(event) => setCountry(event.target.value.replace(/\D/g, '').slice(0, 4))}
        error={wsFields.default_country_code}
        maxLength={4}
        required
      />

      <div className="flex justify-end gap-2 pt-2">
        <Button type="button" variant="outline" onClick={onDone} disabled={saving}>
          Batal
        </Button>
        <Button type="submit" loading={saving} disabled={!dirty || !name.trim() || !wsName.trim() || !country}>
          Simpan
        </Button>
      </div>
    </form>
  )
}

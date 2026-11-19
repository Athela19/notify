import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import Button from '../ui/Button.tsx'
import Card from '../ui/Card.tsx'
import Input from '../ui/Input.tsx'
import SectionHeader from '../ui/SectionHeader.tsx'
import Select from '../ui/Select.tsx'
import Skeleton from '../ui/Skeleton.tsx'
import { useToast } from '../ui/Toast.tsx'
import { useTenant, useUpdateTenant } from '../../hooks/useTenant.ts'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'

const timezoneOptions = [
  'Asia/Jakarta',
  'Asia/Makassar',
  'Asia/Jayapura',
  'Asia/Singapore',
  'UTC',
].map((value) => ({ value, label: value }))

export default function WorkspaceForm() {
  const tenant = useTenant()
  const update = useUpdateTenant()
  const toast = useToast()

  const [name, setName] = useState('')
  const [timezone, setTimezone] = useState('Asia/Jakarta')
  const [country, setCountry] = useState('62')

  useEffect(() => {
    if (!tenant.data) {
      return
    }
    setName(tenant.data.name)
    setTimezone(tenant.data.timezone)
    setCountry(tenant.data.default_country_code ?? '62')
  }, [tenant.data])

  const fields = fieldErrors(update.error)
  const options = timezoneOptions.some((option) => option.value === timezone)
    ? timezoneOptions
    : [{ value: timezone, label: timezone }, ...timezoneOptions]

  useEffect(() => {
    if (tenant.isError) {
      toast.push({
        title: 'Gagal memuat data workspace',
        message: errorMessage(tenant.error),
        tone: 'error',
      })
    }
  }, [tenant.isError, tenant.error, toast])

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    update.mutate(
      {
        name,
        timezone,
        default_country_code: country,
      },
      {
        onSuccess: () =>
          toast.push({ title: 'Workspace diperbarui', tone: 'success' }),
        onError: (err) => {
          if (!Object.keys(fieldErrors(err)).length) {
            toast.push({
              title: 'Gagal memperbarui workspace',
              message: errorMessage(err),
              tone: 'error',
            })
          }
        },
      },
    )
  }

  return (
    <Card>
      <SectionHeader
        title="Workspace"
        description="Nama, zona waktu, dan kode negara yang dipakai di seluruh workspace."
        className="mb-5"
      />

      {tenant.isLoading && !tenant.data ? (
        <div className="space-y-4">
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
          <Skeleton className="h-10 w-full" />
        </div>
      ) : tenant.isError ? (
        <div className="flex flex-col items-start gap-3">
          <p className="text-sm leading-6 text-neutral-600">
            Data workspace gagal dimuat. Periksa koneksi Anda, lalu coba lagi.
          </p>
          <Button size="sm" variant="outline" onClick={() => tenant.refetch()}>
            Coba lagi
          </Button>
        </div>
      ) : (
        <form onSubmit={submit} className="space-y-4" noValidate>
          <Input
            label="Nama workspace"
            name="name"
            value={name}
            onChange={(event) => setName(event.target.value)}
            error={fields.name}
            maxLength={80}
            required
          />

          <div className="grid gap-4 sm:grid-cols-2">
            <Select
              label="Zona waktu"
              options={options}
              value={timezone}
              onValueChange={setTimezone}
              error={fields.timezone}
            />
            <Input
              label="Kode negara"
              name="default_country_code"
              inputMode="numeric"
              value={country}
              onChange={(event) => setCountry(event.target.value.replace(/\D/g, '').slice(0, 4))}
              error={fields.default_country_code}
              maxLength={4}
              required
            />
          </div>

          <div className="flex justify-end">
            <Button
              type="submit"
              loading={update.isPending}
              disabled={!name.trim() || !country}
            >
              Simpan workspace
            </Button>
          </div>
        </form>
      )}
    </Card>
  )
}

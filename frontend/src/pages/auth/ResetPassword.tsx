import { useMutation } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import Button from '../../components/ui/Button.tsx'
import ButtonLink from '../../components/ui/ButtonLink.tsx'
import Input from '../../components/ui/Input.tsx'
import { useToast } from '../../components/ui/Toast.tsx'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function ResetPassword() {
  const [params] = useSearchParams()
  const [email, setEmail] = useState(params.get('email') ?? '')
  const [code, setCode] = useState('')
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [mismatch, setMismatch] = useState('')
  const toast = useToast()

  const reset = useMutation({
    mutationFn: () => authApi.resetPassword(email, code, password),
  })

  const fields = fieldErrors(reset.error)

  useEffect(() => {
    if (!reset.isError) {
      return
    }
    if (Object.keys(fieldErrors(reset.error)).length > 0) {
      return
    }
    toast.push({
      title: 'Gagal mengatur password',
      message: errorMessage(reset.error),
      tone: 'error',
    })
  }, [reset.isError, reset.error, toast])

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (password !== confirm) {
      setMismatch('Konfirmasi password tidak sama.')
      return
    }
    setMismatch('')
    reset.mutate()
  }

  if (reset.isSuccess) {
    return (
      <AuthLayout title="Password diubah">
        <div className="space-y-4">
          <p className="text-sm leading-[1.375rem] text-neutral-500">{reset.data.message}</p>
          <ButtonLink
            to="/login"
            state={{ notice: reset.data.message }}
            size="lg"
            className="w-full"
          >
            Masuk sekarang
          </ButtonLink>
        </div>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout
      title="Atur password"
      footer={
        <Link to="/login" className="font-semibold text-brand-600 hover:text-brand-700">
          Kembali ke halaman masuk
        </Link>
      }
    >
      <form onSubmit={submit} className="space-y-4" noValidate>
        <Input
          label="Email"
          type="email"
          name="email"
          autoComplete="email"
          placeholder="nama@email.com"
          value={email}
          onChange={(event) => setEmail(event.target.value)}
          error={fields.email}
          required
        />
        <Input
          label="Kode OTP"
          name="code"
          inputMode="numeric"
          autoComplete="one-time-code"
          placeholder="000000"
          maxLength={6}
          value={code}
          onChange={(event) => setCode(event.target.value.replace(/\D/g, '').slice(0, 6))}
          error={fields.otp ?? fields.code}
          className="text-center text-lg tracking-[0.4em] tabular"
          required
        />
        <Input
          label="Password baru"
          type="password"
          name="new_password"
          autoComplete="new-password"
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          error={fields.new_password ?? fields.password}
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

        <p className="text-sm leading-[1.375rem] text-neutral-500">
          Masukkan kode reset yang dikirim ke email Anda, lalu buat password baru.
        </p>

        <Button
          type="submit"
          size="lg"
          className="w-full"
          loading={reset.isPending}
          disabled={!email.trim() || code.length !== 6 || !password || !confirm}
        >
          Simpan password
        </Button>
      </form>
    </AuthLayout>
  )
}

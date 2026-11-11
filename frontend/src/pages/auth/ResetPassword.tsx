import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useSearchParams } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import Alert from '../../components/ui/Alert.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function ResetPassword() {
  const [params] = useSearchParams()
  const [email, setEmail] = useState(params.get('email') ?? '')
  const [code, setCode] = useState('')
  const [password, setPassword] = useState('')
  const [confirm, setConfirm] = useState('')
  const [mismatch, setMismatch] = useState('')

  const reset = useMutation({
    mutationFn: () => authApi.resetPassword(email, code, password),
  })

  const fields = fieldErrors(reset.error)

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
          <p className="text-sm leading-[22px] text-neutral-500">{reset.data.message}</p>
          <Link
            to="/login"
            state={{ notice: reset.data.message }}
            className="inline-flex h-11 w-full items-center justify-center rounded-md bg-brand-500 px-5 text-sm font-semibold text-white transition duration-hover hover:bg-brand-600"
          >
            Masuk sekarang
          </Link>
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
        {reset.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(reset.error)}</Alert>
        )}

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

        <p className="text-sm leading-[22px] text-neutral-500">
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

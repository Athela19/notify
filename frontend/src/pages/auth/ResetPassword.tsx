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
      <AuthLayout
        title="Password berhasil diubah"
        description="Gunakan password baru Anda untuk masuk ke Wanot."
      >
        <Link
          to="/login?reset=1"
          className="inline-flex h-11 w-full items-center justify-center rounded-md bg-brand-500 px-5 text-sm font-semibold text-white transition duration-hover hover:bg-brand-600"
        >
          Masuk sekarang
        </Link>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout
      title="Atur password baru"
      description="Masukkan kode reset yang dikirim ke email Anda."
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
          hint="Minimal 10 karakter, kombinasi huruf dan angka."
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
          required
        />

        <Button type="submit" size="lg" className="w-full" loading={reset.isPending}>
          Simpan password
        </Button>
      </form>
    </AuthLayout>
  )
}

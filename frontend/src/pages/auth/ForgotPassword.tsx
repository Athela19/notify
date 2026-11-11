import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import Alert from '../../components/ui/Alert.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function ForgotPassword() {
  const [email, setEmail] = useState('')
  const navigate = useNavigate()

  const forgot = useMutation({
    mutationFn: () => authApi.forgotPassword(email),
  })

  const fields = fieldErrors(forgot.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    forgot.mutate()
  }

  if (forgot.isSuccess) {
    return (
      <AuthLayout
        title="Periksa email Anda"
        description="Jika email terdaftar, kami telah mengirim kode reset password."
        footer={
          <Link to="/login" className="font-semibold text-brand-600 hover:text-brand-700">
            Kembali ke halaman masuk
          </Link>
        }
      >
        <div className="space-y-5">
          <Alert tone="success">
            Kode berlaku 10 menit. Periksa juga folder spam jika email belum terlihat.
          </Alert>
          <Button
            size="lg"
            className="w-full"
            onClick={() =>
              navigate(`/reset-password?email=${encodeURIComponent(email)}`)
            }
          >
            Atur password baru
          </Button>
        </div>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout
      title="Lupa password?"
      description="Masukkan email akun Anda dan kami akan mengirim kode reset password."
      footer={
        <Link to="/login" className="font-semibold text-brand-600 hover:text-brand-700">
          Kembali ke halaman masuk
        </Link>
      }
    >
      <form onSubmit={submit} className="space-y-4" noValidate>
        {forgot.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(forgot.error)}</Alert>
        )}

        <Input
          label="Email"
          type="email"
          name="email"
          autoComplete="email"
          placeholder="nama@perusahaan.com"
          value={email}
          onChange={(event) => setEmail(event.target.value)}
          error={fields.email}
          required
        />

        <Button type="submit" size="lg" className="w-full" loading={forgot.isPending}>
          Kirim kode reset
        </Button>
      </form>
    </AuthLayout>
  )
}

import { useMutation } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { useToast } from '../../components/ui/Toast.tsx'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function ForgotPassword() {
  const [email, setEmail] = useState('')
  const navigate = useNavigate()
  const toast = useToast()

  const forgot = useMutation({
    mutationFn: () => authApi.forgotPassword(email),
  })

  const fields = fieldErrors(forgot.error)

  useEffect(() => {
    if (!forgot.isError) {
      return
    }
    if (Object.keys(fieldErrors(forgot.error)).length > 0) {
      return
    }
    toast.push({
      title: 'Gagal mengirim kode reset',
      message: errorMessage(forgot.error),
      tone: 'error',
    })
  }, [forgot.isError, forgot.error, toast])

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    forgot.mutate()
  }

  if (forgot.isSuccess) {
    return (
      <AuthLayout
        title="Periksa email"
        footer={
          <Link to="/login" className="font-semibold text-brand-600 hover:text-brand-700">
            Kembali ke halaman masuk
          </Link>
        }
      >
        <div className="space-y-4">
          <p className="text-sm leading-[1.375rem] text-neutral-500">{forgot.data.message}</p>
          <Button
            size="lg"
            className="w-full"
            onClick={() => navigate(`/reset-password?email=${encodeURIComponent(email)}`)}
          >
            Atur password baru
          </Button>
        </div>
      </AuthLayout>
    )
  }

  return (
    <AuthLayout
      title="Lupa password"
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

        <p className="text-sm leading-[1.375rem] text-neutral-500">
          Masukkan email akun Anda dan kami akan mengirim kode reset password.
        </p>

        <Button
          type="submit"
          size="lg"
          className="w-full"
          loading={forgot.isPending}
          disabled={!email.trim()}
        >
          Kirim kode reset
        </Button>
      </form>
    </AuthLayout>
  )
}

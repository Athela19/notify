import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import Alert from '../../components/ui/Alert.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { authKeys } from '../../hooks/useMe.ts'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function VerifyEmail() {
  const [params] = useSearchParams()
  const location = useLocation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()

  const [email, setEmail] = useState(params.get('email') ?? '')
  const [code, setCode] = useState('')
  const [cooldown, setCooldown] = useState(0)

  const next = (location.state as { next?: string } | null)?.next ?? '/'

  useEffect(() => {
    if (cooldown <= 0) {
      return
    }
    const timer = window.setInterval(() => {
      setCooldown((value) => Math.max(0, value - 1))
    }, 1000)
    return () => window.clearInterval(timer)
  }, [cooldown])

  const verify = useMutation({
    mutationFn: () => authApi.verifyEmail(email, code),
    onSuccess: (data) => {
      queryClient.setQueryData(authKeys.me, { user: data.user, tenant: data.tenant })
      navigate(next, { replace: true })
    },
  })

  const resend = useMutation({
    mutationFn: () => authApi.resendVerification(email),
    onSuccess: () => setCooldown(60),
  })

  const fields = fieldErrors(verify.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    verify.mutate()
  }

  return (
    <AuthLayout
      title="Verifikasi email"
      description="Masukkan 6 digit kode yang kami kirim ke email Anda."
      footer={
        <>
          Sudah verifikasi?{' '}
          <Link to="/login" className="font-semibold text-brand-600 hover:text-brand-700">
            Masuk
          </Link>
        </>
      }
    >
      <form onSubmit={submit} className="space-y-4" noValidate>
        {verify.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(verify.error)}</Alert>
        )}
        {resend.isSuccess && (
          <Alert tone="success">Kode baru telah dikirim. Periksa kotak masuk dan folder spam.</Alert>
        )}
        {resend.isError && <Alert tone="error">{errorMessage(resend.error)}</Alert>}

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
          hint="Kode berlaku 10 menit."
          className="text-center text-lg tracking-[0.4em] tabular"
          required
        />

        <Button type="submit" size="lg" className="w-full" loading={verify.isPending}>
          Verifikasi
        </Button>

        <Button
          type="button"
          variant="ghost"
          size="md"
          className="w-full"
          onClick={() => resend.mutate()}
          disabled={cooldown > 0 || email === ''}
          loading={resend.isPending}
        >
          {cooldown > 0 ? `Kirim ulang dalam ${cooldown} detik` : 'Kirim ulang kode'}
        </Button>
      </form>
    </AuthLayout>
  )
}

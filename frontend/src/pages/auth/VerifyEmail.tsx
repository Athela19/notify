import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import Alert from '../../components/ui/Alert.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { useToast } from '../../components/ui/Toast.tsx'
import { authKeys } from '../../hooks/useMe.ts'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function VerifyEmail() {
  const [params] = useSearchParams()
  const location = useLocation()
  const navigate = useNavigate()
  const queryClient = useQueryClient()
  const toast = useToast()

  const email = (params.get('email') ?? '').trim()
  const [code, setCode] = useState('')
  const [cooldown, setCooldown] = useState(0)

  const state = location.state as { next?: string; reason?: string } | null
  const next = state?.next ?? '/'
  const fromLogin = state?.reason === 'login'
  const hasEmail = email !== ''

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
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: authKeys.me })
      navigate(next, { replace: true })
    },
  })

  const resend = useMutation({
    mutationFn: () => authApi.resendVerification(email),
    onSuccess: (data) => {
      setCooldown(60)
      toast.push({ title: 'Kode dikirim', message: data.message, tone: 'success' })
    },
    onError: (err) =>
      toast.push({ title: 'Gagal mengirim ulang', message: errorMessage(err), tone: 'error' }),
  })

  const fields = fieldErrors(verify.error)

  useEffect(() => {
    if (!verify.isError) {
      return
    }
    if (Object.keys(fieldErrors(verify.error)).length > 0) {
      return
    }
    toast.push({
      title: 'Verifikasi gagal',
      message: errorMessage(verify.error),
      tone: 'error',
    })
  }, [verify.isError, verify.error, toast])

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    if (!hasEmail || code.length !== 6) {
      return
    }
    verify.mutate()
  }

  return (
    <AuthLayout
      title="Verifikasi email"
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
        {fromLogin && (
          <Alert tone="info">
            Akun Anda belum diverifikasi. Masukkan kode OTP dari email untuk melanjutkan.
          </Alert>
        )}
        {!hasEmail && (
          <Alert tone="warning">
            Email verifikasi tidak ditemukan. Silakan masuk lalu minta kirim ulang kode.
          </Alert>
        )}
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

        <p className="text-sm leading-[1.375rem] text-neutral-500">
          {hasEmail
            ? `Masukkan 6 digit kode yang kami kirim ke email ${email}.`
            : 'Masukkan 6 digit kode yang kami kirim ke email Anda.'}
        </p>

        <Button
          type="submit"
          size="lg"
          className="w-full"
          loading={verify.isPending}
          disabled={!hasEmail || code.length !== 6}
        >
          Verifikasi
        </Button>

        <Button
          type="button"
          variant="ghost"
          size="md"
          className="w-full"
          onClick={() => resend.mutate()}
          disabled={cooldown > 0 || !hasEmail}
          loading={resend.isPending}
        >
          {cooldown > 0 ? `Kirim ulang dalam ${cooldown} detik` : 'Kirim ulang kode'}
        </Button>
      </form>
    </AuthLayout>
  )
}

import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import GoogleSignInButton from '../../components/GoogleSignInButton.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { useToast } from '../../components/ui/Toast.tsx'
import { authKeys } from '../../hooks/useMe.ts'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'
import { ApiError } from '../../services/http.ts'

const ssoErrors: Record<string, string> = {
  sso_not_configured: 'Login Google belum dikonfigurasi. Hubungi admin.',
  sso_denied: 'Login Google dibatalkan. Silakan coba lagi.',
  sso_failed: 'Login Google gagal. Silakan coba lagi.',
  sso_email: 'Email Google tidak tersedia atau belum terverifikasi.',
  account_suspended: 'Akun tidak aktif. Hubungi dukungan.',
}

export default function Login() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const navigate = useNavigate()
  const location = useLocation()
  const [params] = useSearchParams()
  const queryClient = useQueryClient()

  const state = location.state as { from?: string; notice?: string } | null
  const from = state?.from ?? '/'
  const notice = state?.notice
  const ssoError = ssoErrors[params.get('error') ?? '']
  const toast = useToast()

  useEffect(() => {
    if (notice) {
      toast.push({ title: notice, tone: 'success' })
    }
    if (ssoError) {
      toast.push({ title: 'Gagal masuk', message: ssoError, tone: 'error' })
    }
  }, [notice, ssoError, toast])

  const login = useMutation({
    mutationFn: () => authApi.login(email, password),
    onSuccess: () => {
      queryClient.removeQueries({ queryKey: authKeys.me })
      navigate(from, { replace: true })
    },
    onError: (error) => {
      if (error instanceof ApiError && error.code === 'EMAIL_NOT_VERIFIED') {
        navigate(`/verify-email?email=${encodeURIComponent(email)}`, {
          state: { next: from, reason: 'login' },
        })
      }
    },
  })

  const fields = fieldErrors(login.error)
  const unverified = login.error instanceof ApiError && login.error.code === 'EMAIL_NOT_VERIFIED'

  useEffect(() => {
    if (!login.isError || unverified) {
      return
    }
    if (Object.keys(fieldErrors(login.error)).length > 0) {
      return
    }
    toast.push({ title: 'Gagal masuk', message: errorMessage(login.error), tone: 'error' })
  }, [login.isError, login.error, unverified, toast])

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    login.mutate()
  }

  return (
    <AuthLayout
      title="Masuk"
      footer={
        <>
          Belum punya akun?{' '}
          <Link to="/register" className="font-semibold text-brand-600 hover:text-brand-700">
            Daftar
          </Link>
        </>
      }
    >
      <form onSubmit={submit} className="mb-4 space-y-4" noValidate>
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
        <div className="space-y-1.5">
          <Input
            label="Password"
            type="password"
            name="password"
            autoComplete="current-password"
            placeholder="Masukkan password"
            value={password}
            onChange={(event) => setPassword(event.target.value)}
            error={fields.password}
            reveal
            required
          />
          <div className="text-right">
            <Link
              to="/forgot-password"
              className="text-[0.8125rem] font-medium text-brand-600 hover:text-brand-700"
            >
              Lupa password?
            </Link>
          </div>
        </div>

        <Button
          type="submit"
          size="lg"
          className="w-full"
          loading={login.isPending}
          disabled={!email.trim() || !password}
        >
          Masuk
        </Button>
      </form>

      <GoogleSignInButton />
    </AuthLayout>
  )
}

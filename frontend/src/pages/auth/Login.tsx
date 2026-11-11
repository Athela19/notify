import { useMutation, useQueryClient } from '@tanstack/react-query'
import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useLocation, useNavigate, useSearchParams } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import Alert from '../../components/ui/Alert.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { authKeys } from '../../hooks/useMe.ts'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function Login() {
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const navigate = useNavigate()
  const location = useLocation()
  const [params] = useSearchParams()
  const queryClient = useQueryClient()

  const from = (location.state as { from?: string } | null)?.from ?? '/'
  const resetDone = params.get('reset') === '1'

  const login = useMutation({
    mutationFn: () => authApi.login(email, password),
    onSuccess: (data) => {
      queryClient.setQueryData(authKeys.me, { user: data.user, tenant: data.tenant })
      navigate(from, { replace: true })
    },
  })

  const fields = fieldErrors(login.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    login.mutate()
  }

  return (
    <AuthLayout
      title="Masuk ke Wanot"
      description="Kelola perangkat dan kirim notifikasi WhatsApp dari satu dashboard."
      footer={
        <>
          Belum punya akun?{' '}
          <Link to="/register" className="font-semibold text-brand-600 hover:text-brand-700">
            Daftar
          </Link>
        </>
      }
    >
      <form onSubmit={submit} className="space-y-4" noValidate>
        {resetDone && (
          <Alert tone="success">Password berhasil diubah. Silakan masuk dengan password baru.</Alert>
        )}
        {login.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(login.error)}</Alert>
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
            required
          />
          <div className="text-right">
            <Link
              to="/forgot-password"
              className="text-[13px] font-medium text-brand-600 hover:text-brand-700"
            >
              Lupa password?
            </Link>
          </div>
        </div>

        <Button type="submit" size="lg" className="w-full" loading={login.isPending}>
          Masuk
        </Button>
      </form>
    </AuthLayout>
  )
}

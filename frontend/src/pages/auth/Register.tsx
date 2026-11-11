import { useMutation } from '@tanstack/react-query'
import { useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import GoogleSignInButton from '../../components/GoogleSignInButton.tsx'
import Alert from '../../components/ui/Alert.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function Register() {
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const navigate = useNavigate()

  const register = useMutation({
    mutationFn: () => authApi.register(name, email, password),
    onSuccess: (data) => {
      navigate(`/verify-email?email=${encodeURIComponent(data.user.email)}`, { replace: true })
    },
  })

  const fields = fieldErrors(register.error)

  function submit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    register.mutate()
  }

  return (
    <AuthLayout
      title="Daftar"
      footer={
        <>
          Sudah punya akun?{' '}
          <Link to="/login" className="font-semibold text-brand-600 hover:text-brand-700">
            Masuk
          </Link>
        </>
      }
    >
      <form onSubmit={submit} className="mb-4 space-y-4" noValidate>
        {register.isError && !Object.keys(fields).length && (
          <Alert tone="error">{errorMessage(register.error)}</Alert>
        )}

        <Input
          label="Nama"
          name="name"
          autoComplete="name"
          placeholder="Nama lengkap"
          value={name}
          onChange={(event) => setName(event.target.value)}
          error={fields.name}
          required
        />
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
          label="Password"
          type="password"
          name="password"
          autoComplete="new-password"
          placeholder="Buat password"
          value={password}
          onChange={(event) => setPassword(event.target.value)}
          error={fields.password}
          reveal
          required
        />
        <Button
          type="submit"
          size="lg"
          className="w-full"
          loading={register.isPending}
          disabled={!name.trim() || !email.trim() || !password}
        >
          Buat akun
        </Button>
      </form>

      <GoogleSignInButton label="Daftar dengan Google" />
    </AuthLayout>
  )
}

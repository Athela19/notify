import { useMutation } from '@tanstack/react-query'
import { useEffect, useState } from 'react'
import type { FormEvent } from 'react'
import { Link, useNavigate } from 'react-router-dom'
import AuthLayout from '../../components/AuthLayout.tsx'
import GoogleSignInButton from '../../components/GoogleSignInButton.tsx'
import Button from '../../components/ui/Button.tsx'
import Input from '../../components/ui/Input.tsx'
import { useToast } from '../../components/ui/Toast.tsx'
import { errorMessage, fieldErrors } from '../../lib/errors.ts'
import { authApi } from '../../services/auth.ts'

export default function Register() {
  const [name, setName] = useState('')
  const [email, setEmail] = useState('')
  const [password, setPassword] = useState('')
  const navigate = useNavigate()
  const toast = useToast()

  const register = useMutation({
    mutationFn: () => authApi.register(name, email, password),
    onSuccess: (data) => {
      navigate(`/verify-email?email=${encodeURIComponent(data.user.email)}`, { replace: true })
    },
  })

  const fields = fieldErrors(register.error)

  useEffect(() => {
    if (!register.isError) {
      return
    }
    if (Object.keys(fieldErrors(register.error)).length > 0) {
      return
    }
    toast.push({ title: 'Gagal membuat akun', message: errorMessage(register.error), tone: 'error' })
  }, [register.isError, register.error, toast])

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

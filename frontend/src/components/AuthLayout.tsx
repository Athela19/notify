import type { ReactNode } from 'react'
import Logo from './Logo.tsx'
import Card from './ui/Card.tsx'

type Props = {
  title: string
  description: string
  children: ReactNode
  footer?: ReactNode
}

export default function AuthLayout({ title, description, children, footer }: Props) {
  return (
    <div className="flex min-h-full flex-col bg-neutral-50">
      <header className="flex h-16 items-center justify-center px-4">
        <Logo />
      </header>

      <main className="flex flex-1 items-start justify-center px-4 pb-16 pt-4 sm:pt-10">
        <div className="w-full max-w-[420px]">
          <Card className="p-6 sm:p-8">
            <div className="mb-6 space-y-1.5">
              <h1 className="text-[22px] font-semibold leading-[30px] text-neutral-900">{title}</h1>
              <p className="text-sm leading-[22px] text-neutral-500">{description}</p>
            </div>
            {children}
          </Card>
          {footer && <div className="mt-6 text-center text-sm text-neutral-500">{footer}</div>}
        </div>
      </main>
    </div>
  )
}

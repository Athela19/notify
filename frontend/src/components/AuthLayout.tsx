import type { ReactNode } from 'react'
import Card from './ui/Card.tsx'
import PageTitle from './ui/PageTitle.tsx'

type Props = {
  title: string
  children: ReactNode
  footer?: ReactNode
}

export default function AuthLayout({ title, children, footer }: Props) {
  return (
    <div className="flex min-h-full items-center justify-center bg-neutral-50 px-4 py-10">
      <div className="w-full max-w-[26.25rem]">
        <Card padding="none" className="border-neutral-200 p-6 shadow-sm sm:p-8">
          <PageTitle
            as="h1"
            size="auth"
            title={title}
            className="mb-6 text-center"
          />
          {children}
          {footer && <div className="mt-6 text-center text-sm text-neutral-500">{footer}</div>}
        </Card>
      </div>
    </div>
  )
}

import type { ReactNode } from 'react'
import Card from './ui/Card.tsx'

type Props = {
  title: string
  children: ReactNode
  footer?: ReactNode
}

export default function AuthLayout({ title, children, footer }: Props) {
  return (
    <div className="flex min-h-full items-center justify-center bg-neutral-50 px-4 py-10">
      <div className="w-full max-w-[420px]">
        <Card className="border-neutral-200 p-6 shadow-sm sm:p-8">
          <h1 className="mb-6 text-center text-[22px] font-semibold leading-[30px] text-neutral-900">
            {title}
          </h1>
          {children}
          {footer && <div className="mt-6 text-center text-sm text-neutral-500">{footer}</div>}
        </Card>
      </div>
    </div>
  )
}

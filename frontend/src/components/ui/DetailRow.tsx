import type { ReactNode } from 'react'

export default function DetailRow({ label, children }: { label: string; children: ReactNode }) {
  return (
    <div className="flex items-center justify-between gap-4">
      <dt className="shrink-0 text-[12px] text-neutral-500">{label}</dt>
      <dd className="break-words text-right text-[13px] text-neutral-800">{children}</dd>
    </div>
  )
}

import Card from '../components/ui/Card.tsx'

type Props = {
  title: string
  description: string
}

export default function Placeholder({ title, description }: Props) {
  return (
    <section className="space-y-6">
      <header className="space-y-1">
        <h1 className="text-[28px] font-bold leading-9 text-neutral-900">{title}</h1>
        <p className="text-sm text-neutral-500">{description}</p>
      </header>

      <Card className="border-dashed p-10 text-center">
        <p className="text-sm font-medium text-neutral-700">Belum tersedia</p>
        <p className="mt-1 text-[13px] text-neutral-500">
          Fitur ini sedang disiapkan dan akan tersedia pada rilis berikutnya.
        </p>
      </Card>
    </section>
  )
}

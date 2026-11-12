import Card from '../components/ui/Card.tsx'

type Props = {
  title: string
}

export default function Placeholder({ title }: Props) {
  return (
    <section className="space-y-6">
      <header>
        <h1 className="text-[28px] font-bold leading-9 text-neutral-900">{title}</h1>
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

import { Search } from 'lucide-react'
import Input, { type InputProps } from './Input.tsx'

type Props = Omit<InputProps, 'type' | 'leading'> & {
  label?: string
}

export default function SearchInput({ label = 'Cari', hideLabel = true, ...rest }: Props) {
  return (
    <Input
      label={label}
      hideLabel={hideLabel}
      type="search"
      leading={<Search className="h-4 w-4" strokeWidth={1.75} aria-hidden="true" />}
      {...rest}
    />
  )
}

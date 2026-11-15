import Select, { type SelectProps } from './Select.tsx'

type Props = Omit<SelectProps, 'hideLabel'>

export default function FilterSelect(props: Props) {
  return <Select hideLabel {...props} />
}

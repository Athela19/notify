import type { ApiKey } from '../../types/apikey.ts'
import RowActionsMenu from '../ui/RowActionsMenu.tsx'

type Props = {
  apiKey: ApiKey
  onRevoke: (apiKey: ApiKey) => void
  align?: 'left' | 'right'
}

export default function ApiKeyActionsMenu({ apiKey, onRevoke, align = 'right' }: Props) {
  return (
    <RowActionsMenu
      label={`Aksi untuk kunci API ${apiKey.name}`}
      align={align}
      items={[
        {
          label: apiKey.status === 'active' ? 'Cabut key' : 'Key sudah dicabut',
          danger: apiKey.status === 'active',
          disabled: apiKey.status !== 'active',
          onSelect: () => onRevoke(apiKey),
        },
      ]}
    />
  )
}

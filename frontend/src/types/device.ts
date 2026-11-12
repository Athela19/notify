export type DeviceStatus =
  | 'pending'
  | 'connecting'
  | 'qr_pending'
  | 'connected'
  | 'disconnected'
  | 'logged_out'
  | 'error'
  | 'suspended'

export type Device = {
  id: string
  name: string
  phone_number: string | null
  status: DeviceStatus
  last_connected_at: string | null
  created_at: string
  updated_at: string
}

export type CreateDeviceInput = {
  name: string
}

export type DeviceListParams = {
  q?: string
  status?: DeviceStatus | ''
  page?: number
  per_page?: number
}

export type DeviceListMeta = {
  page: number
  per_page: number
  total: number
  total_pages: number
}

export type DeviceListResponse = {
  devices: Device[]
}

export type DeviceResponse = {
  device: Device
}

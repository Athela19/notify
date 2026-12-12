import { apiRequest } from './http.ts'
import type { Meta } from '../types/meta.ts'

export const metaApi = {
  get: () => apiRequest<Meta>('/meta'),
}

import { ApiError } from '../services/http.ts'

export function errorMessage(error: unknown): string {
  if (error instanceof ApiError) {
    return error.message
  }
  return 'Terjadi kesalahan. Coba lagi.'
}

export function fieldErrors(error: unknown): Record<string, string> {
  if (error instanceof ApiError) {
    return error.fields
  }
  return {}
}

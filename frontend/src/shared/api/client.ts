import createClient from 'openapi-fetch'
import type { components, paths } from './schema.gen'

/**
 * Client gọi API có kiểu, sinh từ backend/api/openapi.yaml (`npm run gen:api`).
 * Đổi API ở backend mà quên cập nhật frontend thì `npm run typecheck` sẽ báo lỗi.
 * Gọi cùng nguồn (same-origin) để dùng cookie phiên an toàn, xem docs/security.md.
 */
export const api = createClient<paths>({ baseUrl: '/', credentials: 'same-origin' })

export type Schemas = components['schemas']

/** Ném lỗi khi API trả lỗi, để TanStack Query xử lý trạng thái lỗi thống nhất. */
export function unwrap<T>(result: { data?: T; error?: unknown; response: Response }): T {
  if (result.data === undefined) {
    // Lỗi API theo RFC 9457 (application/problem+json): ưu tiên phần detail.
    const detail = (result.error as { detail?: unknown } | undefined)?.detail
    const suffix = typeof detail === 'string' && detail ? ` (${detail})` : ''
    throw new Error(`API ${result.response.status}: ${result.response.url}${suffix}`)
  }
  return result.data
}

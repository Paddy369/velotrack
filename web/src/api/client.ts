import type { RideDetail, RideSummary } from '@/types'

const BASE_URL = import.meta.env.VITE_API_BASE_URL || ''

async function request<T>(path: string, init?: RequestInit): Promise<T> {
  const res = await fetch(`${BASE_URL}${path}`, init)
  if (!res.ok) {
    let message = `HTTP ${res.status}`
    try {
      const body = await res.json()
      if (body.error) message = body.error
    } catch {
      // ignore parse failure on non-JSON error bodies
    }
    throw new Error(message)
  }
  if (res.status === 204) {
    return undefined as T
  }
  return res.json() as Promise<T>
}

export interface RideFilter {
  activityType?: string
  minDistanceKm?: number
  search?: string
}

export const api = {
  async listRides(filter: RideFilter = {}): Promise<RideSummary[]> {
    const params = new URLSearchParams()
    if (filter.activityType) params.set('activity_type', filter.activityType)
    if (filter.minDistanceKm && filter.minDistanceKm > 0) {
      params.set('min_distance_km', String(filter.minDistanceKm))
    }
    if (filter.search) params.set('q', filter.search)
    const qs = params.toString()
    const data = await request<{ rides: RideSummary[] }>(`/api/v1/rides${qs ? `?${qs}` : ''}`)
    return data.rides ?? []
  },

  async getRide(id: string): Promise<RideDetail> {
    return request<RideDetail>(`/api/v1/rides/${encodeURIComponent(id)}`)
  },

  async uploadRide(formData: FormData): Promise<RideDetail> {
    return request<RideDetail>('/api/v1/rides', {
      method: 'POST',
      body: formData
    })
  },

  async deleteRide(id: string): Promise<void> {
    return request<void>(`/api/v1/rides/${encodeURIComponent(id)}`, {
      method: 'DELETE'
    })
  },

  gpxDownloadUrl(id: string): string {
    return `${BASE_URL}/api/v1/rides/${encodeURIComponent(id)}/gpx`
  }
}

export function formatDuration(seconds: number): string {
  const sec = Math.max(0, Math.floor(seconds))
  const h = Math.floor(sec / 3600)
  const m = Math.floor((sec % 3600) / 60)
  const s = sec % 60
  if (h > 0) {
    return `${h}h ${String(m).padStart(2, '0')}m`
  }
  return `${m}m ${String(s).padStart(2, '0')}s`
}

export function formatDate(iso: string): string {
  return new Date(iso).toLocaleDateString('en-GB', {
    day: '2-digit',
    month: 'short',
    year: 'numeric'
  })
}

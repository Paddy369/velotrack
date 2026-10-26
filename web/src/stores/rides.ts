import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api, type RideFilter } from '@/api/client'
import type { RideDetail, RideSummary } from '@/types'

export const useRidesStore = defineStore('rides', () => {
  const rides = ref<RideSummary[]>([])
  const currentRide = ref<RideDetail | null>(null)
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function fetchRides(filter: RideFilter = {}) {
    loading.value = true
    error.value = null
    try {
      rides.value = await api.listRides(filter)
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load rides'
    } finally {
      loading.value = false
    }
  }

  async function fetchRide(id: string) {
    loading.value = true
    error.value = null
    try {
      currentRide.value = await api.getRide(id)
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load ride'
    } finally {
      loading.value = false
    }
  }

  async function uploadRide(formData: FormData): Promise<RideDetail> {
    const created = await api.uploadRide(formData)
    rides.value = [created, ...rides.value]
    return created
  }

  async function deleteRide(id: string) {
    await api.deleteRide(id)
    rides.value = rides.value.filter((r) => r.id !== id)
    if (currentRide.value?.id === id) {
      currentRide.value = null
    }
  }

  return {
    rides,
    currentRide,
    loading,
    error,
    fetchRides,
    fetchRide,
    uploadRide,
    deleteRide
  }
})

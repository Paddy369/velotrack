import { defineStore } from 'pinia'
import { ref } from 'vue'
import { api } from '@/api/client'
import type { Bike } from '@/types'

export const useBikesStore = defineStore('bikes', () => {
  const bikes = ref<Bike[]>([])
  const loading = ref(false)
  const error = ref<string | null>(null)

  async function fetchBikes() {
    loading.value = true
    error.value = null
    try {
      bikes.value = await api.listBikes()
    } catch (err) {
      error.value = err instanceof Error ? err.message : 'Failed to load bikes'
    } finally {
      loading.value = false
    }
  }

  async function createBike(payload: {
    name: string
    brand: string
    model: string
    bike_type: string
    weight_kg: number
  }) {
    const created = await api.createBike(payload)
    bikes.value = [created, ...bikes.value]
  }

  async function deleteBike(id: string) {
    await api.deleteBike(id)
    bikes.value = bikes.value.filter((b) => b.id !== id)
  }

  async function addComponent(
    bikeId: string,
    payload: { name: string; component_type: string; distance_km: number; max_distance_km: number }
  ) {
    const comp = await api.addBikeComponent(bikeId, payload)
    const bike = bikes.value.find((b) => b.id === bikeId)
    if (bike) {
      bike.components.push(comp)
    }
  }

  async function resetComponent(bikeId: string, componentId: string) {
    const updated = await api.resetBikeComponent(bikeId, componentId)
    const bike = bikes.value.find((b) => b.id === bikeId)
    if (bike) {
      bike.components = bike.components.map((c) => (c.id === componentId ? updated : c))
    }
  }

  async function deleteComponent(bikeId: string, componentId: string) {
    await api.deleteBikeComponent(bikeId, componentId)
    const bike = bikes.value.find((b) => b.id === bikeId)
    if (bike) {
      bike.components = bike.components.filter((c) => c.id !== componentId)
    }
  }

  return {
    bikes,
    loading,
    error,
    fetchBikes,
    createBike,
    deleteBike,
    addComponent,
    resetComponent,
    deleteComponent
  }
})

<script setup lang="ts">
import { onMounted, reactive, ref } from 'vue'
import { useBikesStore } from '@/stores/bikes'
import type { BikeComponent } from '@/types'

const store = useBikesStore()

const showNewBike = ref(false)
const bikeForm = reactive({
  name: '',
  brand: '',
  model: '',
  bike_type: 'road',
  weight_kg: 8.5
})

const addingCompFor = ref<string | null>(null)
const compForm = reactive({
  name: '',
  component_type: 'chain',
  distance_km: 0,
  max_distance_km: 3500
})

async function submitBike() {
  if (!bikeForm.name.trim()) return
  await store.createBike({ ...bikeForm })
  bikeForm.name = ''
  bikeForm.brand = ''
  bikeForm.model = ''
  bikeForm.weight_kg = 8.5
  showNewBike.value = false
}

async function submitComponent(bikeId: string) {
  if (!compForm.name.trim()) return
  await store.addComponent(bikeId, { ...compForm })
  compForm.name = ''
  compForm.distance_km = 0
  addingCompFor.value = null
}

function wearPct(c: BikeComponent): number {
  if (c.max_distance_km <= 0) return 0
  return Math.min(100, Math.round((c.distance_km / c.max_distance_km) * 100))
}

function wearClass(c: BikeComponent): string {
  const pct = wearPct(c)
  if (pct >= 90) return 'danger'
  if (pct >= 70) return 'warn'
  return 'ok'
}

onMounted(() => store.fetchBikes())
</script>

<template>
  <div class="stack">
    <div class="head">
      <div>
        <h1>Bike Garage</h1>
        <p class="muted">Track distance per bike and wear life for chains, tires, and brake pads.</p>
      </div>
      <button class="btn btn-primary" @click="showNewBike = !showNewBike">
        {{ showNewBike ? 'Cancel' : 'Add Bike' }}
      </button>
    </div>

    <form v-if="showNewBike" class="card bike-form" @submit.prevent="submitBike">
      <input v-model="bikeForm.name" type="text" placeholder="Bike name (e.g. Canyon Endurace)" required />
      <input v-model="bikeForm.brand" type="text" placeholder="Brand" />
      <input v-model="bikeForm.model" type="text" placeholder="Model" />
      <select v-model="bikeForm.bike_type">
        <option value="road">Road</option>
        <option value="gravel">Gravel</option>
        <option value="mtb">MTB</option>
        <option value="city">Commuter / City</option>
      </select>
      <input v-model.number="bikeForm.weight_kg" type="number" step="0.1" min="4" max="30" placeholder="Weight (kg)" />
      <button class="btn btn-primary" type="submit">Save Bike</button>
    </form>

    <div v-if="store.loading" class="card muted">Loading bikes...</div>
    <div v-else-if="store.bikes.length === 0" class="card empty muted">
      No bikes in your garage yet. Add a bike and select it when uploading rides to track component wear automatically.
    </div>

    <div v-else class="bikes-list">
      <div v-for="bike in store.bikes" :key="bike.id" class="card bike-card">
        <div class="bike-head">
          <div>
            <div class="bike-title">
              <h2>{{ bike.name }}</h2>
              <span class="badge">{{ bike.bike_type }}</span>
            </div>
            <p class="muted sub">
              {{ [bike.brand, bike.model].filter(Boolean).join(' ') }}
              <span v-if="bike.weight_kg > 0"> · {{ bike.weight_kg.toFixed(1) }} kg</span>
            </p>
          </div>
          <div class="bike-right">
            <strong class="total-km num">{{ bike.total_distance_km.toFixed(1) }} km</strong>
            <button class="btn btn-danger" @click="store.deleteBike(bike.id)">Remove</button>
          </div>
        </div>

        <div class="comp-section">
          <div class="comp-head">
            <h3>Components</h3>
            <button class="btn" @click="addingCompFor = addingCompFor === bike.id ? null : bike.id">
              Add Component
            </button>
          </div>

          <form
            v-if="addingCompFor === bike.id"
            class="comp-form"
            @submit.prevent="submitComponent(bike.id)"
          >
            <input v-model="compForm.name" type="text" placeholder="e.g. Shimano Ultegra Chain" required />
            <select v-model="compForm.component_type">
              <option value="chain">Chain</option>
              <option value="tires">Tires</option>
              <option value="brake_pads">Brake Pads</option>
              <option value="cassette">Cassette</option>
              <option value="other">Other</option>
            </select>
            <input v-model.number="compForm.max_distance_km" type="number" step="100" min="100" placeholder="Max km" />
            <button class="btn btn-primary" type="submit">Add</button>
          </form>

          <div class="comp-list">
            <div v-for="c in bike.components" :key="c.id" class="comp-row">
              <div class="comp-info">
                <div class="comp-label">
                  <strong>{{ c.name }}</strong>
                  <span class="muted num">
                    {{ c.distance_km.toFixed(0) }} / {{ c.max_distance_km.toFixed(0) }} km ({{ wearPct(c) }}%)
                  </span>
                </div>
                <div class="bar-track">
                  <div class="bar-fill" :class="wearClass(c)" :style="{ width: `${wearPct(c)}%` }" />
                </div>
              </div>
              <div class="comp-actions">
                <button class="btn" title="Mark component replaced" @click="store.resetComponent(bike.id, c.id)">
                  Replaced
                </button>
                <button class="btn btn-danger" @click="store.deleteComponent(bike.id, c.id)">×</button>
              </div>
            </div>
          </div>
        </div>
      </div>
    </div>
  </div>
</template>

<style scoped>
.stack {
  display: flex;
  flex-direction: column;
  gap: 1.15rem;
}

.head {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
}

.head h1 {
  margin: 0;
  font-size: 1.5rem;
}

.head p {
  margin: 0.2rem 0 0;
  font-size: 0.9rem;
}

.bike-form {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(160px, 1fr));
  gap: 0.65rem;
}

.bikes-list {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.bike-head {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
  padding-bottom: 0.85rem;
  border-bottom: 1px solid var(--border);
}

.bike-title {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}

.bike-title h2 {
  margin: 0;
  font-size: 1.15rem;
}

.sub {
  margin: 0.2rem 0 0;
  font-size: 0.85rem;
}

.bike-right {
  display: flex;
  align-items: center;
  gap: 0.85rem;
}

.total-km {
  font-size: 1.2rem;
}

.comp-section {
  margin-top: 0.9rem;
}

.comp-head {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 0.7rem;
}

.comp-head h3 {
  margin: 0;
  font-size: 0.95rem;
}

.comp-form {
  display: flex;
  flex-wrap: wrap;
  gap: 0.5rem;
  margin-bottom: 0.85rem;
}

.comp-form input[type='text'] {
  flex: 1 1 180px;
}

.comp-list {
  display: flex;
  flex-direction: column;
  gap: 0.7rem;
}

.comp-row {
  display: flex;
  align-items: center;
  gap: 0.85rem;
}

.comp-info {
  flex: 1;
}

.comp-label {
  display: flex;
  justify-content: space-between;
  font-size: 0.85rem;
  margin-bottom: 0.3rem;
}

.bar-track {
  height: 7px;
  border-radius: 999px;
  background: var(--surface-muted);
  overflow: hidden;
}

.bar-fill {
  height: 100%;
  border-radius: 999px;
  transition: width 0.2s ease;
}

.bar-fill.ok {
  background: var(--green);
}

.bar-fill.warn {
  background: var(--amber);
}

.bar-fill.danger {
  background: var(--red);
}

.comp-actions {
  display: flex;
  gap: 0.35rem;
}

.empty {
  text-align: center;
  padding: 2rem 1rem;
}
</style>

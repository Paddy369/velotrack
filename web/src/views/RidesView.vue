<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRouter } from 'vue-router'
import { useRidesStore } from '@/stores/rides'
import { formatDate, formatDuration } from '@/api/client'
import UploadModal from '@/components/UploadModal.vue'

const store = useRidesStore()
const router = useRouter()

const showUpload = ref(false)
const activityType = ref('')
const search = ref('')
const minDistanceKm = ref<number | undefined>(undefined)

const totals = computed(() => {
  return store.rides.reduce(
    (acc, r) => {
      acc.distance += r.distance_km
      acc.elevation += r.elevation_gain_m
      acc.movingSec += r.moving_time_sec
      return acc
    },
    { distance: 0, elevation: 0, movingSec: 0 }
  )
})

function load() {
  store.fetchRides({
    activityType: activityType.value || undefined,
    search: search.value.trim() || undefined,
    minDistanceKm: minDistanceKm.value
  })
}

function onUploaded(id: string) {
  showUpload.value = false
  router.push(`/rides/${id}`)
}

onMounted(load)
</script>

<template>
  <div class="stack">
    <div class="page-head">
      <div>
        <h1>Activities</h1>
        <p class="muted">Upload GPX tracks from your bike computer or Wear OS watch.</p>
      </div>
      <button class="btn btn-primary" type="button" @click="showUpload = true">Upload GPX</button>
    </div>

    <div class="stats-grid">
      <div class="card stat">
        <span class="stat-label">Activities</span>
        <strong class="stat-value num">{{ store.rides.length }}</strong>
      </div>
      <div class="card stat">
        <span class="stat-label">Total Distance</span>
        <strong class="stat-value num">{{ totals.distance.toFixed(1) }} km</strong>
      </div>
      <div class="card stat">
        <span class="stat-label">Elevation Gain</span>
        <strong class="stat-value num">{{ Math.round(totals.elevation) }} m</strong>
      </div>
      <div class="card stat">
        <span class="stat-label">Moving Time</span>
        <strong class="stat-value num">{{ formatDuration(totals.movingSec) }}</strong>
      </div>
    </div>

    <form class="card filters" @submit.prevent="load">
      <input v-model="search" type="text" placeholder="Search title..." />
      <select v-model="activityType" @change="load">
        <option value="">All activities</option>
        <option value="cycling">Cycling</option>
        <option value="running">Running</option>
        <option value="hiking">Hiking</option>
      </select>
      <input v-model.number="minDistanceKm" type="number" min="0" step="5" placeholder="Min km" />
      <button class="btn" type="submit">Apply</button>
    </form>

    <div v-if="store.error" class="card error-banner">{{ store.error }}</div>
    <div v-else-if="store.loading" class="card muted">Loading activities...</div>
    <div v-else-if="store.rides.length === 0" class="card empty">
      <p>No activities yet. Upload a .gpx file to inspect elevation, splits, and route metrics.</p>
      <button class="btn btn-primary" type="button" @click="showUpload = true">Upload first GPX</button>
    </div>

    <div v-else class="ride-list">
      <RouterLink
        v-for="ride in store.rides"
        :key="ride.id"
        :to="`/rides/${ride.id}`"
        class="card ride-row"
      >
        <div class="ride-main">
          <div class="ride-title-line">
            <h3>{{ ride.title }}</h3>
            <span class="badge">{{ ride.activity_type }}</span>
          </div>
          <p class="muted meta-line">
            {{ formatDate(ride.started_at) }}
            <span v-if="ride.device_name"> · {{ ride.device_name }}</span>
          </p>
        </div>

        <div class="ride-metrics num">
          <div>
            <span class="metric-label">Distance</span>
            <strong>{{ ride.distance_km.toFixed(1) }} km</strong>
          </div>
          <div>
            <span class="metric-label">Moving</span>
            <strong>{{ formatDuration(ride.moving_time_sec) }}</strong>
          </div>
          <div>
            <span class="metric-label">Elevation</span>
            <strong>{{ Math.round(ride.elevation_gain_m) }} m</strong>
          </div>
          <div>
            <span class="metric-label">Avg Speed</span>
            <strong>{{ ride.avg_speed_kmh.toFixed(1) }} km/h</strong>
          </div>
        </div>
      </RouterLink>
    </div>

    <UploadModal v-if="showUpload" @close="showUpload = false" @uploaded="onUploaded" />
  </div>
</template>

<style scoped>
.stack {
  display: flex;
  flex-direction: column;
  gap: 1.15rem;
}

.page-head {
  display: flex;
  align-items: flex-start;
  justify-content: space-between;
  gap: 1rem;
}

.page-head h1 {
  margin: 0;
  font-size: 1.5rem;
}

.page-head p {
  margin: 0.2rem 0 0;
  font-size: 0.9rem;
}

.stats-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(170px, 1fr));
  gap: 0.85rem;
}

.stat {
  display: flex;
  flex-direction: column;
  gap: 0.25rem;
}

.stat-label {
  font-size: 0.78rem;
  color: var(--text-muted);
  text-transform: uppercase;
  letter-spacing: 0.03em;
}

.stat-value {
  font-size: 1.35rem;
}

.filters {
  display: flex;
  flex-wrap: wrap;
  gap: 0.65rem;
  align-items: center;
}

.filters input[type='text'] {
  flex: 1 1 200px;
}

.filters input[type='number'] {
  width: 110px;
}

.ride-list {
  display: flex;
  flex-direction: column;
  gap: 0.75rem;
}

.ride-row {
  display: flex;
  flex-wrap: wrap;
  align-items: center;
  justify-content: space-between;
  gap: 1rem;
  transition: border-color 0.15s ease;
}

.ride-row:hover {
  border-color: var(--accent);
}

.ride-title-line {
  display: flex;
  align-items: center;
  gap: 0.6rem;
}

.ride-title-line h3 {
  margin: 0;
  font-size: 1rem;
}

.meta-line {
  margin: 0.25rem 0 0;
  font-size: 0.82rem;
}

.ride-metrics {
  display: grid;
  grid-template-columns: repeat(4, minmax(86px, auto));
  gap: 1rem;
}

.ride-metrics div {
  display: flex;
  flex-direction: column;
}

.metric-label {
  font-size: 0.72rem;
  color: var(--text-muted);
}

.empty {
  text-align: center;
  padding: 2.5rem 1rem;
}

.error-banner {
  color: var(--red);
  border-color: #fecaca;
}
</style>

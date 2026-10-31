<script setup lang="ts">
import { onMounted } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useRidesStore } from '@/stores/rides'
import { api, formatDate, formatDuration } from '@/api/client'
import RideMap from '@/components/RideMap.vue'
import ElevationChart from '@/components/ElevationChart.vue'
import SplitsTable from '@/components/SplitsTable.vue'

const route = useRoute()
const router = useRouter()
const store = useRidesStore()

async function removeRide() {
  if (!store.currentRide) return
  if (!confirm(`Delete "${store.currentRide.title}"?`)) return
  await store.deleteRide(store.currentRide.id)
  router.push('/')
}

onMounted(() => {
  const id = String(route.params.id)
  store.fetchRide(id)
})
</script>

<template>
  <div v-if="store.loading" class="card muted">Loading activity...</div>
  <div v-else-if="store.error" class="card">{{ store.error }}</div>
  <div v-else-if="store.currentRide" class="stack">
    <div class="header">
      <div>
        <div class="title-row">
          <h1>{{ store.currentRide.title }}</h1>
          <span class="badge">{{ store.currentRide.activity_type }}</span>
        </div>
        <p class="muted meta">
          {{ formatDate(store.currentRide.started_at) }}
          <span v-if="store.currentRide.device_name"> · {{ store.currentRide.device_name }}</span>
        </p>
        <p v-if="store.currentRide.description" class="desc">{{ store.currentRide.description }}</p>
      </div>
      <div class="header-actions">
        <a :href="api.gpxDownloadUrl(store.currentRide.id)" class="btn">Download GPX</a>
        <button class="btn btn-danger" type="button" @click="removeRide">Delete</button>
      </div>
    </div>

    <div class="metrics-grid num">
      <div class="card metric">
        <span>Distance</span>
        <strong>{{ store.currentRide.distance_km.toFixed(2) }} km</strong>
      </div>
      <div class="card metric">
        <span>Moving Time</span>
        <strong>{{ formatDuration(store.currentRide.moving_time_sec) }}</strong>
      </div>
      <div class="card metric">
        <span>Elapsed Time</span>
        <strong>{{ formatDuration(store.currentRide.elapsed_time_sec) }}</strong>
      </div>
      <div class="card metric">
        <span>Elevation Gain</span>
        <strong>{{ Math.round(store.currentRide.elevation_gain_m) }} m</strong>
      </div>
      <div class="card metric">
        <span>Avg Speed</span>
        <strong>{{ store.currentRide.avg_speed_kmh.toFixed(1) }} km/h</strong>
      </div>
      <div class="card metric">
        <span>Max Speed</span>
        <strong>{{ store.currentRide.max_speed_kmh.toFixed(1) }} km/h</strong>
      </div>
    </div>

    <RideMap :points="store.currentRide.simplified_route" />
    <ElevationChart :points="store.currentRide.simplified_route" />
    <SplitsTable :splits="store.currentRide.km_splits" />
  </div>
</template>

<style scoped>
.stack {
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
}

.header {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: flex-start;
  gap: 1rem;
}

.title-row {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.title-row h1 {
  margin: 0;
  font-size: 1.5rem;
}

.meta {
  margin: 0.25rem 0 0;
  font-size: 0.85rem;
}

.desc {
  margin: 0.5rem 0 0;
  font-size: 0.92rem;
}

.header-actions {
  display: flex;
  gap: 0.5rem;
}

.metrics-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(150px, 1fr));
  gap: 0.75rem;
}

.metric {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.metric span {
  font-size: 0.75rem;
  color: var(--text-muted);
  text-transform: uppercase;
}

.metric strong {
  font-size: 1.25rem;
}
</style>

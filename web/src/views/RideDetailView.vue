<script setup lang="ts">
import { computed, onMounted, ref } from 'vue'
import { useRoute, useRouter } from 'vue-router'
import { useRidesStore } from '@/stores/rides'
import { useBikesStore } from '@/stores/bikes'
import { api, formatDate, formatDuration } from '@/api/client'
import RideMap, { type ColorMode } from '@/components/RideMap.vue'
import ElevationChart from '@/components/ElevationChart.vue'
import SplitsTable from '@/components/SplitsTable.vue'
import ZoneChart from '@/components/ZoneChart.vue'

const route = useRoute()
const router = useRouter()
const store = useRidesStore()
const bikesStore = useBikesStore()

const colorMode = ref<ColorMode>('grade')
const hoveredIdx = ref<number | null>(null)

const attachedBike = computed(() => {
  const id = store.currentRide?.bike_id
  if (!id) return null
  return bikesStore.bikes.find((b) => b.id === id) ?? null
})

async function removeRide() {
  if (!store.currentRide) return
  if (!confirm(`Delete "${store.currentRide.title}"?`)) return
  await store.deleteRide(store.currentRide.id)
  router.push('/')
}

onMounted(() => {
  store.fetchRide(String(route.params.id))
  if (bikesStore.bikes.length === 0) {
    bikesStore.fetchBikes()
  }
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
          <span v-if="attachedBike"> · Bike: {{ attachedBike.name }}</span>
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
      <div v-if="store.currentRide.sensors?.avg_heart_rate_bpm" class="card metric">
        <span>Avg / Max HR</span>
        <strong>{{ store.currentRide.sensors.avg_heart_rate_bpm }} / {{ store.currentRide.sensors.max_heart_rate_bpm }} bpm</strong>
      </div>
      <div v-if="store.currentRide.sensors?.avg_power_watts" class="card metric">
        <span>Avg / Max Power</span>
        <strong>{{ store.currentRide.sensors.avg_power_watts }} / {{ store.currentRide.sensors.max_power_watts }} W</strong>
      </div>
      <div v-if="store.currentRide.sensors?.avg_cadence_rpm" class="card metric">
        <span>Avg Cadence</span>
        <strong>{{ store.currentRide.sensors.avg_cadence_rpm }} rpm</strong>
      </div>
    </div>

    <div class="map-controls">
      <span class="muted">Route shading:</span>
      <button class="btn" :class="{ active: colorMode === 'grade' }" @click="colorMode = 'grade'">Grade (%)</button>
      <button class="btn" :class="{ active: colorMode === 'speed' }" @click="colorMode = 'speed'">Speed (km/h)</button>
      <button class="btn" :class="{ active: colorMode === 'solid' }" @click="colorMode = 'solid'">Solid</button>
    </div>

    <RideMap
      :points="store.currentRide.simplified_route"
      :color-mode="colorMode"
      :active-index="hoveredIdx"
    />

    <ElevationChart
      :points="store.currentRide.simplified_route"
      @hover="(idx) => (hoveredIdx = idx)"
    />

    <div
      v-if="(store.currentRide.sensors?.hr_zones?.length || 0) > 0 || (store.currentRide.sensors?.power_zones?.length || 0) > 0"
      class="zones-grid"
    >
      <ZoneChart
        v-if="store.currentRide.sensors?.hr_zones?.length"
        title="Heart Rate Zones"
        :subtitle="`Avg ${store.currentRide.sensors.avg_heart_rate_bpm} bpm`"
        :buckets="store.currentRide.sensors.hr_zones"
      />
      <ZoneChart
        v-if="store.currentRide.sensors?.power_zones?.length"
        title="Power Zones"
        :subtitle="`Avg ${store.currentRide.sensors.avg_power_watts} W`"
        :buckets="store.currentRide.sensors.power_zones"
      />
    </div>

    <div v-if="store.currentRide.climbs && store.currentRide.climbs.length > 0" class="card">
      <h3>Detected Climbs</h3>
      <div class="climbs-grid num">
        <div v-for="cl in store.currentRide.climbs" :key="cl.index" class="climb-item">
          <div class="climb-top">
            <strong>Climb #{{ cl.index }}</strong>
            <span class="cat-badge">{{ cl.category }}</span>
          </div>
          <p class="muted climb-range">km {{ cl.start_km.toFixed(1) }} – {{ cl.end_km.toFixed(1) }}</p>
          <div class="climb-stats">
            <span>{{ (cl.length_m / 1000).toFixed(2) }} km</span>
            <span>+{{ Math.round(cl.elevation_gain_m) }} m</span>
            <span>{{ cl.avg_grade_pct.toFixed(1) }}% avg</span>
            <span>{{ cl.max_grade_pct.toFixed(1) }}% max</span>
          </div>
        </div>
      </div>
    </div>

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

.map-controls {
  display: flex;
  align-items: center;
  gap: 0.45rem;
  font-size: 0.85rem;
}

.map-controls .btn.active {
  border-color: var(--accent);
  color: var(--accent);
  background: #fff7f4;
}

h3 {
  margin: 0 0 0.8rem;
  font-size: 1rem;
}

.climbs-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(220px, 1fr));
  gap: 0.75rem;
}

.zones-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(320px, 1fr));
  gap: 0.9rem;
}

.climb-item {
  border: 1px solid var(--border);
  border-radius: 6px;
  padding: 0.8rem;
}

.climb-top {
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.cat-badge {
  font-size: 0.72rem;
  font-weight: 600;
  padding: 0.12rem 0.45rem;
  border-radius: 4px;
  background: #fff7f4;
  color: var(--accent);
  border: 1px solid #fed7aa;
}

.climb-range {
  margin: 0.2rem 0 0.5rem;
  font-size: 0.8rem;
}

.climb-stats {
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  font-size: 0.84rem;
  font-weight: 500;
}
</style>

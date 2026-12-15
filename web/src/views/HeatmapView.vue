<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import L from 'leaflet'
import { api, formatDate } from '@/api/client'
import type { HeatmapRoute } from '@/types'

const mapEl = ref<HTMLDivElement | null>(null)
const activityType = ref('')
const routes = ref<HeatmapRoute[]>([])
const loading = ref(false)
const error = ref<string | null>(null)

let map: L.Map | null = null
let layerGroup: L.LayerGroup | null = null

async function load() {
  loading.value = true
  error.value = null
  try {
    routes.value = await api.getHeatmap(activityType.value || undefined)
    renderHeatmap()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Failed to load heatmap'
  } finally {
    loading.value = false
  }
}

function renderHeatmap() {
  if (!map || !layerGroup) return
  layerGroup.clearLayers()
  if (routes.value.length === 0) return

  const bounds = L.latLngBounds([])

  for (const r of routes.value) {
    if (!r.points || r.points.length < 2) continue
    const latLngs: L.LatLngExpression[] = r.points.map((p) => {
      bounds.extend([p.lat, p.lon])
      return [p.lat, p.lon]
    })

    // Soft outer glow + crisp core make overlapping routes visually stand out.
    L.polyline(latLngs, {
      color: '#ff6b2b',
      weight: 8,
      opacity: 0.16,
      interactive: false
    }).addTo(layerGroup)

    const line = L.polyline(latLngs, {
      color: '#e84e1b',
      weight: 3,
      opacity: 0.55
    })
    line.bindPopup(
      `<strong>${r.title}</strong><br/>${formatDate(r.started_at)} · ${r.distance_km.toFixed(1)} km<br/><a href="/rides/${r.id}">Open activity</a>`
    )
    line.addTo(layerGroup)
  }

  if (bounds.isValid()) {
    map.fitBounds(bounds, { padding: [24, 24] })
  }
}

onMounted(() => {
  if (mapEl.value) {
    map = L.map(mapEl.value, { scrollWheelZoom: true }).setView([48.137, 11.576], 11)
    L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png', {
      attribution: '&copy; OpenStreetMap contributors',
      maxZoom: 19
    }).addTo(map)
    layerGroup = L.layerGroup().addTo(map)
  }
  load()
})

watch(activityType, load)

onBeforeUnmount(() => {
  map?.remove()
  map = null
})
</script>

<template>
  <div class="stack">
    <div class="head">
      <div>
        <h1>Personal Heatmap</h1>
        <p class="muted">All uploaded tracks overlaid on one map. Frequently ridden corridors glow brighter.</p>
      </div>
      <div class="controls">
        <select v-model="activityType">
          <option value="">All activities</option>
          <option value="cycling">Cycling</option>
          <option value="running">Running</option>
          <option value="hiking">Hiking</option>
        </select>
        <span class="badge num">{{ routes.length }} routes</span>
      </div>
    </div>

    <div v-if="error" class="card">{{ error }}</div>
    <div ref="mapEl" class="heatmap-canvas" />
    <p v-if="!loading && routes.length === 0" class="muted">
      Upload a few GPX tracks to populate your heatmap.
    </p>
  </div>
</template>

<style scoped>
.stack {
  display: flex;
  flex-direction: column;
  gap: 1rem;
}

.head {
  display: flex;
  flex-wrap: wrap;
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

.controls {
  display: flex;
  align-items: center;
  gap: 0.65rem;
}

.heatmap-canvas {
  width: 100%;
  height: 560px;
  border-radius: var(--radius);
  border: 1px solid var(--border);
  overflow: hidden;
  background: #1a1d24;
}

.heatmap-canvas :deep(.leaflet-tile-pane) {
  filter: invert(100%) hue-rotate(180deg) brightness(90%) contrast(88%) saturate(55%);
}
</style>

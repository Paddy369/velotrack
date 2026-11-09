<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import L from 'leaflet'
import type { GeoPoint } from '@/types'

export type ColorMode = 'solid' | 'grade' | 'speed'

const props = withDefaults(
  defineProps<{
    points: GeoPoint[]
    colorMode?: ColorMode
    activeIndex?: number | null
  }>(),
  {
    colorMode: 'grade',
    activeIndex: null
  }
)

const mapEl = ref<HTMLDivElement | null>(null)
let map: L.Map | null = null
let routeLayer: L.LayerGroup | null = null
let hoverMarker: L.CircleMarker | null = null

function gradeColor(grade: number): string {
  if (grade >= 9) return '#b91c1c'
  if (grade >= 6) return '#dc2626'
  if (grade >= 3.5) return '#ea580c'
  if (grade >= 1.5) return '#eab308'
  if (grade >= -2) return '#16a34a'
  return '#2563eb'
}

function speedColor(speedKmh: number): string {
  if (speedKmh >= 38) return '#dc2626'
  if (speedKmh >= 30) return '#ea580c'
  if (speedKmh >= 22) return '#eab308'
  if (speedKmh >= 14) return '#16a34a'
  return '#2563eb'
}

function renderRoute() {
  if (!map || !routeLayer) return
  routeLayer.clearLayers()
  if (props.points.length < 2) return

  const bounds = L.latLngBounds([])

  if (props.colorMode === 'solid') {
    const latLngs: L.LatLngExpression[] = props.points.map((p) => {
      bounds.extend([p.lat, p.lon])
      return [p.lat, p.lon]
    })
    L.polyline(latLngs, { color: '#e84e1b', weight: 4, opacity: 0.9 }).addTo(routeLayer)
  } else {
    for (let i = 1; i < props.points.length; i++) {
      const prev = props.points[i - 1]
      const cur = props.points[i]
      bounds.extend([prev.lat, prev.lon])
      bounds.extend([cur.lat, cur.lon])
      const color =
        props.colorMode === 'grade'
          ? gradeColor(cur.grade_pct ?? 0)
          : speedColor(cur.speed_kmh ?? 0)
      L.polyline(
        [
          [prev.lat, prev.lon],
          [cur.lat, cur.lon]
        ],
        { color, weight: 4.5, opacity: 0.92 }
      ).addTo(routeLayer)
    }
  }

  const start = props.points[0]
  const end = props.points[props.points.length - 1]
  L.circleMarker([start.lat, start.lon], {
    radius: 6,
    color: '#ffffff',
    weight: 2,
    fillColor: '#16a34a',
    fillOpacity: 1
  }).addTo(routeLayer)
  L.circleMarker([end.lat, end.lon], {
    radius: 6,
    color: '#ffffff',
    weight: 2,
    fillColor: '#dc2626',
    fillOpacity: 1
  }).addTo(routeLayer)

  if (bounds.isValid()) {
    map.fitBounds(bounds, { padding: [24, 24] })
  }
}

function updateHoverMarker() {
  if (!map) return
  const idx = props.activeIndex
  if (idx == null || idx < 0 || idx >= props.points.length) {
    if (hoverMarker) {
      hoverMarker.remove()
      hoverMarker = null
    }
    return
  }

  const pt = props.points[idx]
  if (!hoverMarker) {
    hoverMarker = L.circleMarker([pt.lat, pt.lon], {
      radius: 7,
      color: '#181c23',
      weight: 2.5,
      fillColor: '#ffffff',
      fillOpacity: 1
    }).addTo(map)
  } else {
    hoverMarker.setLatLng([pt.lat, pt.lon])
  }
}

onMounted(() => {
  if (!mapEl.value) return
  map = L.map(mapEl.value, { scrollWheelZoom: true })
  L.tileLayer('https://{s}.tile.openstreetmap.org/{z}/{x}/{y}.png', {
    attribution: '&copy; OpenStreetMap contributors',
    maxZoom: 19
  }).addTo(map)
  routeLayer = L.layerGroup().addTo(map)
  renderRoute()
  updateHoverMarker()
})

watch(() => [props.points, props.colorMode], renderRoute, { deep: true })
watch(() => props.activeIndex, updateHoverMarker)

onBeforeUnmount(() => {
  map?.remove()
  map = null
  hoverMarker = null
})
</script>

<template>
  <div class="map-wrap">
    <div ref="mapEl" class="ride-map" />
    <div v-if="colorMode === 'grade'" class="legend">
      <span class="leg-item"><i style="background: #2563eb" />Descent</span>
      <span class="leg-item"><i style="background: #16a34a" />Flat</span>
      <span class="leg-item"><i style="background: #eab308" />2–3.5%</span>
      <span class="leg-item"><i style="background: #ea580c" />3.5–6%</span>
      <span class="leg-item"><i style="background: #dc2626" />6–9%</span>
      <span class="leg-item"><i style="background: #b91c1c" />9%+</span>
    </div>
    <div v-else-if="colorMode === 'speed'" class="legend">
      <span class="leg-item"><i style="background: #2563eb" />&lt;14 km/h</span>
      <span class="leg-item"><i style="background: #16a34a" />14–22</span>
      <span class="leg-item"><i style="background: #eab308" />22–30</span>
      <span class="leg-item"><i style="background: #ea580c" />30–38</span>
      <span class="leg-item"><i style="background: #dc2626" />38+</span>
    </div>
  </div>
</template>

<style scoped>
.map-wrap {
  position: relative;
}

.ride-map {
  width: 100%;
  height: 420px;
  border-radius: var(--radius);
  overflow: hidden;
  border: 1px solid var(--border);
}

.legend {
  position: absolute;
  bottom: 12px;
  left: 12px;
  z-index: 500;
  display: flex;
  flex-wrap: wrap;
  gap: 0.6rem;
  padding: 0.35rem 0.65rem;
  border-radius: 6px;
  background: rgba(255, 255, 255, 0.92);
  border: 1px solid var(--border);
  font-size: 0.72rem;
}

.leg-item {
  display: inline-flex;
  align-items: center;
  gap: 0.3rem;
}

.leg-item i {
  display: inline-block;
  width: 10px;
  height: 4px;
  border-radius: 2px;
}
</style>

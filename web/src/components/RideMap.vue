<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import L from 'leaflet'
import type { GeoPoint } from '@/types'

const props = defineProps<{
  points: GeoPoint[]
}>()

const mapEl = ref<HTMLDivElement | null>(null)
let map: L.Map | null = null
let routeLayer: L.LayerGroup | null = null

function renderRoute() {
  if (!map || !routeLayer) return
  routeLayer.clearLayers()
  if (props.points.length < 2) return

  const latLngs: L.LatLngExpression[] = props.points.map((p) => [p.lat, p.lon])
  const poly = L.polyline(latLngs, {
    color: '#e84e1b',
    weight: 4,
    opacity: 0.9
  })
  poly.addTo(routeLayer)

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

  map.fitBounds(poly.getBounds(), { padding: [24, 24] })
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
})

watch(() => props.points, renderRoute, { deep: true })

onBeforeUnmount(() => {
  map?.remove()
  map = null
})
</script>

<template>
  <div ref="mapEl" class="ride-map" />
</template>

<style scoped>
.ride-map {
  width: 100%;
  height: 400px;
  border-radius: var(--radius);
  overflow: hidden;
  border: 1px solid var(--border);
}
</style>

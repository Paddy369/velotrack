<script setup lang="ts">
import type { Split } from '@/types'
import { formatDuration } from '@/api/client'

defineProps<{
  splits: Split[]
}>()

function formatPace(speedKmh: number): string {
  if (speedKmh <= 0) return '—'
  const minPerKm = 60 / speedKmh
  const mins = Math.floor(minPerKm)
  const secs = Math.round((minPerKm - mins) * 60)
  return `${mins}:${String(secs).padStart(2, '0')} /km`
}
</script>

<template>
  <div class="card">
    <h3>Kilometer Splits</h3>
    <p v-if="splits.length === 0" class="muted">No splits recorded.</p>
    <div v-else class="table-wrap">
      <table class="splits-table num">
        <thead>
          <tr>
            <th>KM</th>
            <th>Distance</th>
            <th>Time</th>
            <th>Avg Speed</th>
            <th>Pace</th>
            <th>Elev Diff</th>
          </tr>
        </thead>
        <tbody>
          <tr v-for="s in splits" :key="s.km_index">
            <td>{{ s.km_index }}</td>
            <td>{{ s.distance_km.toFixed(2) }} km</td>
            <td>{{ formatDuration(s.duration_sec) }}</td>
            <td>{{ s.avg_speed_kmh.toFixed(1) }} km/h</td>
            <td>{{ formatPace(s.avg_speed_kmh) }}</td>
            <td :class="{ pos: s.elevation_diff_m > 0, neg: s.elevation_diff_m < 0 }">
              {{ s.elevation_diff_m > 0 ? '+' : '' }}{{ s.elevation_diff_m.toFixed(0) }} m
            </td>
          </tr>
        </tbody>
      </table>
    </div>
  </div>
</template>

<style scoped>
h3 {
  margin: 0 0 0.85rem;
  font-size: 1rem;
}

.table-wrap {
  overflow-x: auto;
}

.splits-table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.875rem;
}

.splits-table th,
.splits-table td {
  text-align: left;
  padding: 0.5rem 0.65rem;
  border-bottom: 1px solid var(--border);
}

.splits-table th {
  font-size: 0.75rem;
  text-transform: uppercase;
  letter-spacing: 0.03em;
  color: var(--text-muted);
}

.pos {
  color: var(--accent);
}

.neg {
  color: var(--green);
}
</style>

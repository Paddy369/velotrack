<script setup lang="ts">
import { nextTick, onBeforeUnmount, onMounted, ref } from 'vue'
import * as echarts from 'echarts'
import { useRidesStore } from '@/stores/rides'
import { api, formatDate, formatDuration } from '@/api/client'
import type { CompareResponse } from '@/types'

const ridesStore = useRidesStore()

const baseId = ref('')
const targetId = ref('')
const comparing = ref(false)
const error = ref<string | null>(null)
const result = ref<CompareResponse | null>(null)

const chartEl = ref<HTMLDivElement | null>(null)
let chart: echarts.ECharts | null = null

async function runCompare() {
  if (!baseId.value || !targetId.value || baseId.value === targetId.value) {
    error.value = 'Pick two different activities to compare.'
    return
  }
  comparing.value = true
  error.value = null
  try {
    result.value = await api.compareRides(baseId.value, targetId.value)
    await nextTick()
    renderDeltaChart()
  } catch (err) {
    error.value = err instanceof Error ? err.message : 'Comparison failed'
  } finally {
    comparing.value = false
  }
}

function renderDeltaChart() {
  if (!chartEl.value || !result.value) return
  if (!chart) {
    chart = echarts.init(chartEl.value)
  }
  const deltas = result.value.split_deltas
  chart.setOption({
    tooltip: {
      trigger: 'axis',
      valueFormatter: (v: unknown) => `${Number(v) > 0 ? '+' : ''}${v} s`
    },
    grid: { left: 52, right: 20, top: 24, bottom: 32 },
    xAxis: {
      type: 'category',
      data: deltas.map((d) => `km ${d.km_index}`)
    },
    yAxis: {
      type: 'value',
      name: 'Delta (s)'
    },
    series: [
      {
        name: 'Cumulative gap (target vs base)',
        type: 'line',
        data: deltas.map((d) => d.cumulative_delta_sec),
        smooth: true,
        lineStyle: { color: '#e84e1b', width: 2.5 },
        markLine: {
          silent: true,
          symbol: 'none',
          lineStyle: { type: 'dashed', color: '#94a3b8' },
          data: [{ yAxis: 0 }]
        }
      }
    ]
  })
}

function fmtSignedSec(sec: number): string {
  const sign = sec > 0 ? '+' : sec < 0 ? '-' : ''
  const abs = Math.abs(sec)
  const m = Math.floor(abs / 60)
  const s = abs % 60
  return m > 0 ? `${sign}${m}m ${String(s).padStart(2, '0')}s` : `${sign}${s}s`
}

onMounted(async () => {
  if (ridesStore.rides.length === 0) {
    await ridesStore.fetchRides()
  }
  if (ridesStore.rides.length >= 2) {
    baseId.value = ridesStore.rides[1].id
    targetId.value = ridesStore.rides[0].id
  }
})

onBeforeUnmount(() => {
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div class="stack">
    <div>
      <h1>Compare Activities</h1>
      <p class="muted">Compare kilometer splits and cumulative time gaps via the Telemetry CompareRides RPC.</p>
    </div>

    <form class="card picker" @submit.prevent="runCompare">
      <div class="field">
        <label>Baseline Activity (A)</label>
        <select v-model="baseId">
          <option value="">Select activity...</option>
          <option v-for="r in ridesStore.rides" :key="r.id" :value="r.id">
            {{ r.title }} ({{ formatDate(r.started_at) }} · {{ r.distance_km.toFixed(1) }} km)
          </option>
        </select>
      </div>

      <div class="field">
        <label>Target Activity (B)</label>
        <select v-model="targetId">
          <option value="">Select activity...</option>
          <option v-for="r in ridesStore.rides" :key="r.id" :value="r.id">
            {{ r.title }} ({{ formatDate(r.started_at) }} · {{ r.distance_km.toFixed(1) }} km)
          </option>
        </select>
      </div>

      <button class="btn btn-primary" type="submit" :disabled="comparing">
        {{ comparing ? 'Comparing...' : 'Compare' }}
      </button>
    </form>

    <div v-if="error" class="card err">{{ error }}</div>

    <template v-if="result">
      <div class="summary-grid num">
        <div class="card stat">
          <span>Moving Time Diff (B vs A)</span>
          <strong :class="result.moving_time_diff_sec <= 0 ? 'faster' : 'slower'">
            {{ fmtSignedSec(result.moving_time_diff_sec) }}
          </strong>
        </div>
        <div class="card stat">
          <span>Avg Speed Diff</span>
          <strong :class="result.avg_speed_diff_kmh >= 0 ? 'faster' : 'slower'">
            {{ result.avg_speed_diff_kmh >= 0 ? '+' : '' }}{{ result.avg_speed_diff_kmh.toFixed(2) }} km/h
          </strong>
        </div>
        <div class="card stat">
          <span>Distance Diff</span>
          <strong>{{ result.distance_diff_km >= 0 ? '+' : '' }}{{ result.distance_diff_km.toFixed(2) }} km</strong>
        </div>
        <div class="card stat">
          <span>Elevation Diff</span>
          <strong>{{ result.elevation_gain_diff_m >= 0 ? '+' : '' }}{{ Math.round(result.elevation_gain_diff_m) }} m</strong>
        </div>
      </div>

      <div v-if="result.split_deltas.length > 0" class="card">
        <h3>Cumulative Time Gap (negative = Target faster)</h3>
        <div ref="chartEl" class="delta-chart" />
      </div>

      <div v-if="result.split_deltas.length > 0" class="card">
        <h3>Split-by-Split Comparison</h3>
        <div class="table-wrap">
          <table class="num">
            <thead>
              <tr>
                <th>KM</th>
                <th>Base (A)</th>
                <th>Target (B)</th>
                <th>Split Delta</th>
                <th>Cumulative</th>
                <th>Speed Diff</th>
              </tr>
            </thead>
            <tbody>
              <tr v-for="d in result.split_deltas" :key="d.km_index">
                <td>{{ d.km_index }}</td>
                <td>{{ formatDuration(d.base_duration_sec) }}</td>
                <td>{{ formatDuration(d.target_duration_sec) }}</td>
                <td :class="d.delta_sec <= 0 ? 'faster' : 'slower'">{{ fmtSignedSec(d.delta_sec) }}</td>
                <td :class="d.cumulative_delta_sec <= 0 ? 'faster' : 'slower'">
                  {{ fmtSignedSec(d.cumulative_delta_sec) }}
                </td>
                <td>{{ d.speed_diff_kmh >= 0 ? '+' : '' }}{{ d.speed_diff_kmh.toFixed(1) }} km/h</td>
              </tr>
            </tbody>
          </table>
        </div>
      </div>
    </template>
  </div>
</template>

<style scoped>
.stack {
  display: flex;
  flex-direction: column;
  gap: 1.1rem;
}

h1 {
  margin: 0;
  font-size: 1.5rem;
}

p {
  margin: 0.2rem 0 0;
  font-size: 0.9rem;
}

.picker {
  display: flex;
  flex-wrap: wrap;
  align-items: flex-end;
  gap: 0.85rem;
}

.field {
  display: flex;
  flex-direction: column;
  gap: 0.3rem;
  flex: 1 1 240px;
}

.field label {
  font-size: 0.8rem;
  color: var(--text-muted);
}

.summary-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(180px, 1fr));
  gap: 0.75rem;
}

.stat {
  display: flex;
  flex-direction: column;
  gap: 0.2rem;
}

.stat span {
  font-size: 0.74rem;
  color: var(--text-muted);
  text-transform: uppercase;
}

.stat strong {
  font-size: 1.25rem;
}

.faster {
  color: var(--green);
}

.slower {
  color: var(--red);
}

.err {
  color: var(--red);
  border-color: #fecaca;
}

h3 {
  margin: 0 0 0.75rem;
  font-size: 1rem;
}

.delta-chart {
  width: 100%;
  height: 240px;
}

.table-wrap {
  overflow-x: auto;
}

table {
  width: 100%;
  border-collapse: collapse;
  font-size: 0.875rem;
}

th,
td {
  text-align: left;
  padding: 0.5rem 0.65rem;
  border-bottom: 1px solid var(--border);
}

th {
  font-size: 0.74rem;
  color: var(--text-muted);
  text-transform: uppercase;
}
</style>

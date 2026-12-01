<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts'
import type { GeoPoint } from '@/types'

const props = defineProps<{
  points: GeoPoint[]
}>()

const emit = defineEmits<{
  hover: [index: number | null]
}>()

const chartEl = ref<HTMLDivElement | null>(null)
let chart: echarts.ECharts | null = null

function renderChart() {
  if (!chart) return
  const xData = props.points.map((p) => p.distance_km.toFixed(2))
  const eleData = props.points.map((p) => p.elevation_m)
  const speedData = props.points.map((p) => p.speed_kmh ?? 0)
  const hasHR = props.points.some((p) => (p.heart_rate_bpm ?? 0) > 0)
  const hrData = props.points.map((p) => p.heart_rate_bpm || null)

  const series: echarts.SeriesOption[] = [
    {
      name: 'Elevation',
      type: 'line',
      yAxisIndex: 0,
      data: eleData,
      showSymbol: false,
      smooth: true,
      lineStyle: { color: '#e84e1b', width: 2 },
      areaStyle: {
        color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
          { offset: 0, color: 'rgba(232, 78, 27, 0.25)' },
          { offset: 1, color: 'rgba(232, 78, 27, 0.02)' }
        ])
      }
    },
    {
      name: 'Speed',
      type: 'line',
      yAxisIndex: 1,
      data: speedData,
      showSymbol: false,
      smooth: true,
      lineStyle: { color: '#2563eb', width: 1.5, opacity: 0.75 }
    }
  ]

  if (hasHR) {
    series.push({
      name: 'Heart Rate',
      type: 'line',
      yAxisIndex: 2,
      data: hrData,
      showSymbol: false,
      smooth: true,
      lineStyle: { color: '#dc2626', width: 1.5, opacity: 0.85 }
    })
  }

  chart.setOption({
    tooltip: {
      trigger: 'axis',
      formatter: (params: unknown) => {
        const items = Array.isArray(params) ? params : [params]
        const idx = (items[0] as { dataIndex?: number })?.dataIndex ?? 0
        const pt = props.points[idx]
        if (!pt) return ''
        const lines = [
          `<strong>${pt.distance_km.toFixed(2)} km</strong>`,
          `Elevation: ${pt.elevation_m.toFixed(1)} m`,
          `Grade: ${pt.grade_pct > 0 ? '+' : ''}${pt.grade_pct.toFixed(1)} %`,
          `Speed: ${pt.speed_kmh.toFixed(1)} km/h`
        ]
        if (pt.heart_rate_bpm) lines.push(`Heart Rate: ${pt.heart_rate_bpm} bpm`)
        if (pt.cadence_rpm) lines.push(`Cadence: ${pt.cadence_rpm} rpm`)
        if (pt.power_watts) lines.push(`Power: ${pt.power_watts} W`)
        return lines.join('<br/>')
      }
    },
    legend: { right: 16, top: 0, textStyle: { fontSize: 12 } },
    grid: { left: 48, right: hasHR ? 86 : 48, top: 30, bottom: 32 },
    xAxis: {
      type: 'category',
      data: xData,
      name: 'km',
      boundaryGap: false
    },
    yAxis: [
      {
        type: 'value',
        name: 'Elev (m)',
        scale: true
      },
      {
        type: 'value',
        name: 'km/h',
        min: 0,
        splitLine: { show: false }
      },
      {
        type: 'value',
        name: 'bpm',
        show: hasHR,
        offset: 42,
        scale: true,
        splitLine: { show: false }
      }
    ],
    series
  }, true)
}

function onResize() {
  chart?.resize()
}

onMounted(() => {
  if (!chartEl.value) return
  chart = echarts.init(chartEl.value)
  chart.on('updateAxisPointer', (ev: unknown) => {
    const info = (ev as { axesInfo?: Array<{ value?: number }> }).axesInfo
    if (info && info.length > 0 && typeof info[0].value === 'number') {
      emit('hover', info[0].value)
    }
  })
  chart.on('globalout', () => emit('hover', null))
  renderChart()
  window.addEventListener('resize', onResize)
})

watch(() => props.points, renderChart, { deep: true })

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div class="card">
    <div class="chart-head">
      <h3>Elevation &amp; Speed Profile</h3>
      <span class="muted hint">Hover along the profile to track position on the map</span>
    </div>
    <div ref="chartEl" class="chart-box" />
  </div>
</template>

<style scoped>
.chart-head {
  display: flex;
  flex-wrap: wrap;
  justify-content: space-between;
  align-items: baseline;
  gap: 0.5rem;
  margin-bottom: 0.5rem;
}

.chart-head h3 {
  margin: 0;
  font-size: 1rem;
}

.hint {
  font-size: 0.78rem;
}

.chart-box {
  width: 100%;
  height: 260px;
}
</style>

<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts'
import type { GeoPoint } from '@/types'

const props = defineProps<{
  points: GeoPoint[]
}>()

const chartEl = ref<HTMLDivElement | null>(null)
let chart: echarts.ECharts | null = null

function renderChart() {
  if (!chart) return
  const xData = props.points.map((p) => p.distance_km.toFixed(2))
  const eleData = props.points.map((p) => p.elevation_m)

  chart.setOption({
    tooltip: {
      trigger: 'axis',
      valueFormatter: (val: unknown) => `${val} m`
    },
    grid: { left: 48, right: 20, top: 18, bottom: 32 },
    xAxis: {
      type: 'category',
      data: xData,
      name: 'km',
      boundaryGap: false
    },
    yAxis: {
      type: 'value',
      name: 'm',
      scale: true
    },
    series: [
      {
        name: 'Elevation',
        type: 'line',
        data: eleData,
        showSymbol: false,
        smooth: true,
        lineStyle: { color: '#e84e1b', width: 2 },
        areaStyle: {
          color: new echarts.graphic.LinearGradient(0, 0, 0, 1, [
            { offset: 0, color: 'rgba(232, 78, 27, 0.28)' },
            { offset: 1, color: 'rgba(232, 78, 27, 0.02)' }
          ])
        }
      }
    ]
  })
}

function onResize() {
  chart?.resize()
}

onMounted(() => {
  if (!chartEl.value) return
  chart = echarts.init(chartEl.value)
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
    <h3>Elevation Profile</h3>
    <div ref="chartEl" class="chart-box" />
  </div>
</template>

<style scoped>
h3 {
  margin: 0 0 0.75rem;
  font-size: 1rem;
}

.chart-box {
  width: 100%;
  height: 240px;
}
</style>

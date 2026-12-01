<script setup lang="ts">
import { onBeforeUnmount, onMounted, ref, watch } from 'vue'
import * as echarts from 'echarts'
import type { ZoneBucket } from '@/types'
import { formatDuration } from '@/api/client'

const props = defineProps<{
  title: string
  subtitle?: string
  buckets: ZoneBucket[]
}>()

const chartEl = ref<HTMLDivElement | null>(null)
let chart: echarts.ECharts | null = null

const zoneColors = ['#60a5fa', '#22c55e', '#eab308', '#f97316', '#dc2626']

function render() {
  if (!chart) return
  chart.setOption({
    tooltip: {
      trigger: 'axis',
      axisPointer: { type: 'shadow' },
      formatter: (params: unknown) => {
        const items = Array.isArray(params) ? params : [params]
        const idx = (items[0] as { dataIndex?: number })?.dataIndex ?? 0
        const b = props.buckets[idx]
        if (!b) return ''
        return `<strong>${b.label}</strong><br/>${b.percentage.toFixed(1)}% (${formatDuration(b.duration_sec)})`
      }
    },
    grid: { left: 108, right: 44, top: 8, bottom: 20 },
    xAxis: {
      type: 'value',
      max: 100,
      axisLabel: { formatter: '{value}%' }
    },
    yAxis: {
      type: 'category',
      data: props.buckets.map((b) => b.label),
      inverse: true
    },
    series: [
      {
        type: 'bar',
        barWidth: 18,
        data: props.buckets.map((b, i) => ({
          value: b.percentage,
          itemStyle: {
            color: zoneColors[i % zoneColors.length],
            borderRadius: [0, 4, 4, 0]
          }
        })),
        label: {
          show: true,
          position: 'right',
          formatter: '{c}%',
          fontSize: 11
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
  render()
  window.addEventListener('resize', onResize)
})

watch(() => props.buckets, render, { deep: true })

onBeforeUnmount(() => {
  window.removeEventListener('resize', onResize)
  chart?.dispose()
  chart = null
})
</script>

<template>
  <div class="card">
    <div class="zone-head">
      <h3>{{ title }}</h3>
      <span v-if="subtitle" class="muted sub">{{ subtitle }}</span>
    </div>
    <div ref="chartEl" class="zone-chart" />
  </div>
</template>

<style scoped>
.zone-head {
  display: flex;
  justify-content: space-between;
  align-items: baseline;
  margin-bottom: 0.5rem;
}

.zone-head h3 {
  margin: 0;
  font-size: 1rem;
}

.sub {
  font-size: 0.8rem;
}

.zone-chart {
  width: 100%;
  height: 195px;
}
</style>

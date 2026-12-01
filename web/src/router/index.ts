import { createRouter, createWebHistory } from 'vue-router'
import RidesView from '@/views/RidesView.vue'
import RideDetailView from '@/views/RideDetailView.vue'
import GarageView from '@/views/GarageView.vue'
import HeatmapView from '@/views/HeatmapView.vue'
import CompareView from '@/views/CompareView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'rides', component: RidesView },
    { path: '/rides/:id', name: 'ride-detail', component: RideDetailView },
    { path: '/garage', name: 'garage', component: GarageView },
    { path: '/heatmap', name: 'heatmap', component: HeatmapView },
    { path: '/compare', name: 'compare', component: CompareView }
  ]
})

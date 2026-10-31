import { createRouter, createWebHistory } from 'vue-router'
import RidesView from '@/views/RidesView.vue'
import RideDetailView from '@/views/RideDetailView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'rides', component: RidesView },
    { path: '/rides/:id', name: 'ride-detail', component: RideDetailView }
  ]
})

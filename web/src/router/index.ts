import { createRouter, createWebHistory } from 'vue-router'
import RidesView from '@/views/RidesView.vue'

export const router = createRouter({
  history: createWebHistory(),
  routes: [
    { path: '/', name: 'rides', component: RidesView }
  ]
})

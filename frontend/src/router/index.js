import { createRouter, createWebHistory } from 'vue-router'
import HealthView from '../features/health/HealthView.vue'

export default createRouter({
  history: createWebHistory(),
  routes: [{ path: '/', name: 'health', component: HealthView }],
})

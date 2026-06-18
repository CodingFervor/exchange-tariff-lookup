import { createRouter, createWebHistory } from 'vue-router'

const routes = [
  { path: '/', redirect: '/rate' },
  { path: '/rate', name: 'rate', component: () => import('../views/RateView.vue') },
  { path: '/tariff', name: 'tariff', component: () => import('../views/TariffView.vue') },
  { path: '/hscode', name: 'hscode', component: () => import('../views/HscodeView.vue') },
]

const router = createRouter({
  history: createWebHistory(),
  routes,
})

export default router

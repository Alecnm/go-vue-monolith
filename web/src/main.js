import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import { createPinia } from 'pinia'
import App from './App.vue'
import Home from './components/Home.vue'
import Login from './components/Login.vue'
import { useAuthStore } from './stores/auth'

const routes = [
  { 
    path: '/', 
    name: 'home',
    component: Home,
    meta: { requiresAuth: false }
  },
  { 
    path: '/login', 
    name: 'login',
    component: Login,
    meta: { requiresAuth: false }
  }
]

const router = createRouter({
  history: createWebHistory(),
  routes
})

// Navigation guard for authentication
router.beforeEach((to) => {
  const authStore = useAuthStore()
  
  // If route requires auth and user is not authenticated
  if (to.meta.requiresAuth && !authStore.isAuthenticated) {
    return '/login'
  }
  
  // If user is authenticated and trying to access login page
  if (to.name === 'login' && authStore.isAuthenticated) {
    return '/'
  }
})

const pinia = createPinia()
const app = createApp(App)

app.use(pinia)
app.use(router)

// Initialize auth store after pinia is installed
const authStore = useAuthStore()
authStore.initAuth()

app.mount('#app')
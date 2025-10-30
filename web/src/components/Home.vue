<template>
  <div class="home">
    <div class="hero">
      <h1>{{ appName }}</h1>
      <p class="subtitle">A production-ready Go-Vue framework</p>
    </div>

    <div class="welcome-section" v-if="isAuthenticated">
      <h2>Welcome back!</h2>
      <p>You are successfully authenticated. Start building your application by:</p>
      <ul class="feature-list">
        <li>Adding new components to <code>web/src/components/</code></li>
        <li>Creating API endpoints in <code>internal/handlers/</code></li>
        <li>Defining models in <code>internal/models/</code></li>
        <li>Writing business logic in <code>internal/services/</code></li>
      </ul>
    </div>

    <div class="features" v-else>
      <h2>Framework Features</h2>
      <div class="feature-grid">
        <div class="feature-card">
          <h3>🔐 Authentication</h3>
          <p>JWT-based auth system with login/logout</p>
        </div>
        <div class="feature-card">
          <h3>🗄️ Database</h3>
          <p>Multi-database support with GORM</p>
        </div>
        <div class="feature-card">
          <h3>🧪 Testing</h3>
          <p>Comprehensive testing framework</p>
        </div>
        <div class="feature-card">
          <h3>🚀 Deployment</h3>
          <p>Docker-ready production setup</p>
        </div>
      </div>
      
      <div class="cta">
        <router-link to="/login" class="btn btn-primary">Get Started</router-link>
      </div>
    </div>

    <div class="api-status">
      <h3>API Status</h3>
      <div class="status-indicator" :class="{ 'online': apiStatus.online, 'offline': !apiStatus.online }">
        <span class="status-dot"></span>
        <span>{{ apiStatus.message }}</span>
      </div>
      <div class="api-info" v-if="apiStatus.online">
        <p><strong>Service:</strong> {{ apiStatus.service }}</p>
        <p><strong>Version:</strong> {{ apiStatus.version || 'v1.0.0' }}</p>
      </div>
    </div>
  </div>
</template>

<script>
import { ref, computed, onMounted } from 'vue'
import axios from 'axios'
import { useAuthStore } from '../stores/auth'

export default {
  name: 'Home',
  setup() {
    const authStore = useAuthStore()
    const apiStatus = ref({
      online: false,
      message: 'Checking...',
      service: '',
      version: ''
    })

    const appName = import.meta.env.VITE_APP_NAME || 'Go-Vue Framework'
    const isAuthenticated = computed(() => authStore.isAuthenticated)

    const checkApiHealth = async () => {
      try {
        const response = await axios.get('/api/health')
        apiStatus.value = {
          online: true,
          message: 'API Online',
          service: response.data.service || 'Go-Vue Framework',
          version: response.data.version || 'v1.0.0'
        }
      } catch (error) {
        console.error('Failed to fetch API health:', error)
        apiStatus.value = {
          online: false,
          message: 'API Offline',
          service: '',
          version: ''
        }
      }
    }

    onMounted(() => {
      checkApiHealth()
    })

    return {
      appName,
      isAuthenticated,
      apiStatus
    }
  }
}
</script>

<style scoped>
.home {
  padding: 2rem 0;
}

.hero {
  text-align: center;
  margin-bottom: 3rem;
}

.hero h1 {
  font-size: 3rem;
  color: #2c3e50;
  margin-bottom: 1rem;
}

.subtitle {
  font-size: 1.2rem;
  color: #7f8c8d;
  margin: 0;
}

.welcome-section {
  background: white;
  padding: 2rem;
  border-radius: 8px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  margin-bottom: 3rem;
}

.welcome-section h2 {
  color: #27ae60;
  margin-bottom: 1rem;
}

.feature-list {
  list-style: none;
  padding: 0;
}

.feature-list li {
  padding: 0.5rem 0;
  color: #5a6c7d;
}

.feature-list li:before {
  content: "👉 ";
  margin-right: 0.5rem;
}

.feature-list code {
  background: #f8f9fa;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-family: 'Courier New', monospace;
}

.features h2 {
  text-align: center;
  color: #2c3e50;
  margin-bottom: 2rem;
}

.feature-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(250px, 1fr));
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.feature-card {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  text-align: center;
  transition: transform 0.3s;
}

.feature-card:hover {
  transform: translateY(-5px);
}

.feature-card h3 {
  color: #2c3e50;
  margin-bottom: 1rem;
  font-size: 1.3rem;
}

.feature-card p {
  color: #7f8c8d;
  margin: 0;
}

.cta {
  text-align: center;
  margin-bottom: 3rem;
}

.api-status {
  background: white;
  padding: 2rem;
  border-radius: 8px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
}

.api-status h3 {
  color: #2c3e50;
  margin-bottom: 1rem;
  text-align: center;
}

.status-indicator {
  display: flex;
  align-items: center;
  justify-content: center;
  gap: 0.5rem;
  margin-bottom: 1rem;
  font-weight: bold;
}

.status-indicator.online {
  color: #27ae60;
}

.status-indicator.offline {
  color: #e74c3c;
}

.status-dot {
  width: 12px;
  height: 12px;
  border-radius: 50%;
  background-color: currentColor;
}

.api-info {
  text-align: center;
  color: #7f8c8d;
}

.api-info p {
  margin: 0.25rem 0;
}
</style>
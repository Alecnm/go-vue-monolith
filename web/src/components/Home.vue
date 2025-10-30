<template>
  <div class="home">
    <div class="hero">
      <h1>Welcome to Go-Vue Monolith</h1>
      <p class="hero-subtitle">
        A proof of concept demonstrating how to build a monolithic application
        with Go backend and Vue.js frontend.
      </p>
    </div>

    <div class="features">
      <div class="feature-card">
        <h3>🚀 Go Backend</h3>
        <p>Fast and efficient REST API built with Gin framework</p>
        <ul>
          <li>RESTful API endpoints</li>
          <li>Static file serving</li>
          <li>CORS support</li>
          <li>JSON responses</li>
        </ul>
      </div>

      <div class="feature-card">
        <h3>🎨 Vue.js Frontend</h3>
        <p>Modern reactive frontend built with Vue 3 and Vite</p>
        <ul>
          <li>Component-based architecture</li>
          <li>Vue Router for SPA navigation</li>
          <li>Axios for API communication</li>
          <li>Responsive design</li>
        </ul>
      </div>

      <div class="feature-card">
        <h3>📦 Monolithic Deployment</h3>
        <p>Single binary deployment with embedded static assets</p>
        <ul>
          <li>Embedded static files</li>
          <li>Single Docker container</li>
          <li>Easy deployment</li>
          <li>Production ready</li>
        </ul>
      </div>
    </div>

    <div class="api-status" v-if="healthStatus">
      <h3>API Health Status</h3>
      <div class="status-card" :class="{ 'status-ok': healthStatus.status === 'OK' }">
        <p><strong>Status:</strong> {{ healthStatus.status }}</p>
        <p><strong>Service:</strong> {{ healthStatus.service }}</p>
        <p><strong>Timestamp:</strong> {{ healthStatus.timestamp }}</p>
      </div>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'Home',
  data() {
    return {
      healthStatus: null
    }
  },
  async mounted() {
    try {
      const response = await axios.get('/api/health')
      this.healthStatus = response.data
    } catch (error) {
      console.error('Failed to fetch health status:', error)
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
  margin-bottom: 4rem;
}

.hero h1 {
  font-size: 3rem;
  color: #2c3e50;
  margin-bottom: 1rem;
}

.hero-subtitle {
  font-size: 1.2rem;
  color: #7f8c8d;
  max-width: 600px;
  margin: 0 auto;
  line-height: 1.6;
}

.features {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 2rem;
  margin-bottom: 4rem;
}

.feature-card {
  background: white;
  padding: 2rem;
  border-radius: 8px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  border-left: 4px solid #3498db;
}

.feature-card h3 {
  color: #2c3e50;
  margin-bottom: 1rem;
  font-size: 1.5rem;
}

.feature-card p {
  color: #7f8c8d;
  margin-bottom: 1rem;
}

.feature-card ul {
  list-style: none;
  padding: 0;
}

.feature-card li {
  padding: 0.25rem 0;
  color: #5a6c7d;
}

.feature-card li:before {
  content: "✓ ";
  color: #27ae60;
  font-weight: bold;
}

.api-status {
  text-align: center;
}

.api-status h3 {
  color: #2c3e50;
  margin-bottom: 1rem;
}

.status-card {
  background: white;
  padding: 1.5rem;
  border-radius: 8px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  display: inline-block;
  min-width: 300px;
  border-left: 4px solid #e74c3c;
}

.status-card.status-ok {
  border-left-color: #27ae60;
}

.status-card p {
  margin: 0.5rem 0;
  color: #5a6c7d;
}
</style>
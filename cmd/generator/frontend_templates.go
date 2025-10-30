package main

// Frontend templates

// Template for package.json
const packageJSONTemplate = `{
  "name": "{{.ProjectName}}-frontend",
  "version": "1.0.0",
  "description": "{{if .Description}}{{.Description}}{{else}}Frontend for {{.ProjectName}}{{end}}",
  "type": "module",
  "scripts": {
    "dev": "vite",
    "build": "vite build",
    "preview": "vite preview"
  },
  "dependencies": {
    "vue": "^3.4.0",
    "vue-router": "^4.2.0",
    "pinia": "^2.1.0",
    "axios": "^1.6.0"
  },
  "devDependencies": {
    "@vitejs/plugin-vue": "^5.0.0",
    "vite": "^5.0.0"
  }
}
`

// Template for vite.config.js
const viteConfigTemplate = `import { defineConfig } from 'vite'
import vue from '@vitejs/plugin-vue'

export default defineConfig({
  plugins: [vue()],
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:8080',
        changeOrigin: true
      }
    }
  },
  build: {
    outDir: 'dist',
    assetsDir: 'assets'
  }
})
`

// Template for index.html
const indexHTMLTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
    <meta charset="UTF-8">
    <meta name="viewport" content="width=device-width, initial-scale=1.0">
    <title>{{.ProjectName}}</title>
    <style>
        body {
            margin: 0;
            font-family: -apple-system, BlinkMacSystemFont, 'Segoe UI', 'Roboto', 'Oxygen',
                'Ubuntu', 'Cantarell', 'Fira Sans', 'Droid Sans', 'Helvetica Neue',
                sans-serif;
            -webkit-font-smoothing: antialiased;
            -moz-osx-font-smoothing: grayscale;
        }
        
        #app {
            min-height: 100vh;
        }
    </style>
</head>
<body>
    <div id="app"></div>
    <script type="module" src="/src/main.js"></script>
</body>
</html>
`

// Template for main.js
const mainJSTemplate = `import { createApp } from 'vue'
import { createRouter, createWebHistory } from 'vue-router'
import { createPinia } from 'pinia'
import App from './App.vue'

// Import components
import Home from './components/Home.vue'{{if .IncludeAuth}}
import Login from './components/Login.vue'{{end}}{{if .IncludeExamples}}
import Examples from './components/Examples.vue'{{end}}

// Define routes
const routes = [
  { path: '/', name: 'Home', component: Home },{{if .IncludeAuth}}
  { path: '/login', name: 'Login', component: Login },{{end}}{{if .IncludeExamples}}
  { path: '/examples', name: 'Examples', component: Examples },{{end}}
]

// Create router
const router = createRouter({
  history: createWebHistory(),
  routes
})

// Create app
const app = createApp(App)

// Use plugins
app.use(createPinia())
app.use(router)

// Mount app
app.mount('#app')
`

// Template for App.vue
const appVueTemplate = `<template>
  <div id="app">
    <nav class="navbar">
      <div class="nav-container">
        <router-link to="/" class="nav-logo">
          {{.ProjectName}}
        </router-link>
        <div class="nav-menu">
          <router-link to="/" class="nav-link">Home</router-link>{{if .IncludeExamples}}
          <router-link to="/examples" class="nav-link">Examples</router-link>{{end}}{{if .IncludeAuth}}
          <template v-if="authStore.isAuthenticated">
            <span class="nav-link">Welcome, {{ authStore.user?.first_name }}!</span>
            <button @click="logout" class="nav-button">Logout</button>
          </template>
          <template v-else>
            <router-link to="/login" class="nav-link">Login</router-link>
          </template>{{end}}
        </div>
      </div>
    </nav>

    <main class="main-content">
      <router-view />
    </main>

    <footer class="footer">
      <p>&copy; 2024 {{.ProjectName}}. {{if .Author}}Built by {{.Author}}.{{end}}</p>
    </footer>
  </div>
</template>

<script setup>{{if .IncludeAuth}}
import { useAuthStore } from './stores/auth.js'
import { useRouter } from 'vue-router'

const authStore = useAuthStore()
const router = useRouter()

const logout = async () => {
  await authStore.logout()
  router.push('/login')
}{{end}}
</script>

<style scoped>
.navbar {
  background-color: #2c3e50;
  color: white;
  padding: 1rem 0;
  box-shadow: 0 2px 4px rgba(0,0,0,0.1);
}

.nav-container {
  max-width: 1200px;
  margin: 0 auto;
  padding: 0 1rem;
  display: flex;
  justify-content: space-between;
  align-items: center;
}

.nav-logo {
  font-size: 1.5rem;
  font-weight: bold;
  color: white;
  text-decoration: none;
}

.nav-menu {
  display: flex;
  align-items: center;
  gap: 1rem;
}

.nav-link {
  color: white;
  text-decoration: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  transition: background-color 0.3s;
}

.nav-link:hover {
  background-color: rgba(255, 255, 255, 0.1);
}

.nav-link.router-link-active {
  background-color: #3498db;
}

.nav-button {
  background-color: #e74c3c;
  color: white;
  border: none;
  padding: 0.5rem 1rem;
  border-radius: 4px;
  cursor: pointer;
  transition: background-color 0.3s;
}

.nav-button:hover {
  background-color: #c0392b;
}

.main-content {
  min-height: calc(100vh - 140px);
  max-width: 1200px;
  margin: 0 auto;
  padding: 2rem 1rem;
}

.footer {
  background-color: #34495e;
  color: white;
  text-align: center;
  padding: 1rem;
  margin-top: auto;
}

.footer p {
  margin: 0;
}
</style>
`

// Template for Home.vue
const homeVueTemplate = `<template>
  <div class="home">
    <div class="hero">
      <h1>Welcome to {{.ProjectName}}</h1>
      <p class="hero-description">
        {{if .Description}}{{.Description}}{{else}}A modern full-stack application built with Go and Vue.js{{end}}
      </p>
      <div class="hero-actions">{{if .IncludeExamples}}
        <router-link to="/examples" class="btn btn-primary">
          View Examples
        </router-link>{{end}}{{if .IncludeAuth}}
        <router-link v-if="!authStore.isAuthenticated" to="/login" class="btn btn-secondary">
          Get Started
        </router-link>{{end}}
      </div>
    </div>

    <div class="features">
      <h2>Features</h2>
      <div class="features-grid">
        <div class="feature-card">
          <h3>🚀 Go Backend</h3>
          <p>High-performance backend built with Go and Gin framework</p>
        </div>
        <div class="feature-card">
          <h3>🎨 Vue.js Frontend</h3>
          <p>Modern, reactive user interface with Vue.js 3 and Vite</p>
        </div>{{if .IncludeAuth}}
        <div class="feature-card">
          <h3>🔐 Authentication</h3>
          <p>Secure JWT-based authentication with refresh tokens</p>
        </div>{{end}}
        <div class="feature-card">
          <h3>🗄️ Database Support</h3>
          <p>Support for SQLite, PostgreSQL, and MySQL databases</p>
        </div>
        <div class="feature-card">
          <h3>🧪 Testing</h3>
          <p>Comprehensive testing framework with utilities</p>
        </div>
        <div class="feature-card">
          <h3>🐳 Docker Ready</h3>
          <p>Docker support with docker-compose for easy deployment</p>
        </div>
      </div>
    </div>
  </div>
</template>

<script setup>{{if .IncludeAuth}}
import { useAuthStore } from '../stores/auth.js'

const authStore = useAuthStore(){{end}}
</script>

<style scoped>
.home {
  text-align: center;
}

.hero {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 4rem 2rem;
  border-radius: 12px;
  margin-bottom: 3rem;
}

.hero h1 {
  font-size: 3rem;
  margin-bottom: 1rem;
  font-weight: 700;
}

.hero-description {
  font-size: 1.2rem;
  margin-bottom: 2rem;
  opacity: 0.9;
  max-width: 600px;
  margin-left: auto;
  margin-right: auto;
}

.hero-actions {
  display: flex;
  gap: 1rem;
  justify-content: center;
  flex-wrap: wrap;
}

.btn {
  padding: 0.75rem 2rem;
  border-radius: 8px;
  text-decoration: none;
  font-weight: 600;
  transition: all 0.3s ease;
  display: inline-block;
}

.btn-primary {
  background-color: #3498db;
  color: white;
}

.btn-primary:hover {
  background-color: #2980b9;
  transform: translateY(-2px);
}

.btn-secondary {
  background-color: transparent;
  color: white;
  border: 2px solid white;
}

.btn-secondary:hover {
  background-color: white;
  color: #667eea;
}

.features h2 {
  font-size: 2.5rem;
  margin-bottom: 2rem;
  color: #2c3e50;
}

.features-grid {
  display: grid;
  grid-template-columns: repeat(auto-fit, minmax(300px, 1fr));
  gap: 2rem;
  margin-top: 2rem;
}

.feature-card {
  background: white;
  padding: 2rem;
  border-radius: 12px;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  transition: transform 0.3s ease;
}

.feature-card:hover {
  transform: translateY(-5px);
}

.feature-card h3 {
  font-size: 1.5rem;
  margin-bottom: 1rem;
  color: #2c3e50;
}

.feature-card p {
  color: #7f8c8d;
  line-height: 1.6;
}

@media (max-width: 768px) {
  .hero h1 {
    font-size: 2rem;
  }
  
  .hero-actions {
    flex-direction: column;
    align-items: center;
  }
  
  .features-grid {
    grid-template-columns: 1fr;
  }
}
</style>
`
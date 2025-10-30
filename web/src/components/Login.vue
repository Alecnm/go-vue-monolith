<template>
  <div class="login-container">
    <div class="login-card">
      <div class="login-header">
        <h1>{{ appName }}</h1>
        <p>Sign in to continue</p>
      </div>

      <form @submit.prevent="handleLogin" class="login-form">
        <div v-if="error" class="alert alert-error">
          {{ error }}
        </div>

        <div class="form-group">
          <label for="email" class="form-label">Email</label>
          <input
            id="email"
            v-model="form.email"
            type="email"
            class="form-input"
            placeholder="Enter your email"
            required
            :disabled="isLoading"
          />
        </div>

        <div class="form-group">
          <label for="password" class="form-label">Password</label>
          <input
            id="password"
            v-model="form.password"
            type="password"
            class="form-input"
            placeholder="Enter your password"
            required
            :disabled="isLoading"
          />
        </div>

        <button
          type="submit"
          class="btn btn-primary login-btn"
          :disabled="isLoading"
        >
          <span v-if="isLoading">Signing in...</span>
          <span v-else>Sign In</span>
        </button>
      </form>

      <div class="demo-credentials">
        <h4>Demo Credentials</h4>
        <p><strong>Email:</strong> demo@example.com</p>
        <p><strong>Password:</strong> password</p>
        <button @click="fillDemoCredentials" class="btn btn-secondary demo-btn">
          Use Demo Credentials
        </button>
      </div>
    </div>
  </div>
</template>

<script>
import { ref } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth'

export default {
  name: 'Login',
  setup() {
    const router = useRouter()
    const authStore = useAuthStore()
    
    const appName = import.meta.env.VITE_APP_NAME || 'Go-Vue Framework'
    const isLoading = ref(false)
    const error = ref('')
    
    const form = ref({
      email: '',
      password: ''
    })

    const handleLogin = async () => {
      if (!form.value.email || !form.value.password) {
        error.value = 'Please fill in all fields'
        return
      }

      isLoading.value = true
      error.value = ''

      try {
        await authStore.login(form.value.email, form.value.password)
        router.push('/')
      } catch (err) {
        error.value = err.message || 'Login failed. Please try again.'
      } finally {
        isLoading.value = false
      }
    }

    const fillDemoCredentials = () => {
      form.value.email = 'demo@example.com'
      form.value.password = 'password'
    }

    return {
      appName,
      form,
      isLoading,
      error,
      handleLogin,
      fillDemoCredentials
    }
  }
}
</script>

<style scoped>
.login-container {
  min-height: 100vh;
  display: flex;
  align-items: center;
  justify-content: center;
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  padding: 2rem;
}

.login-card {
  background: white;
  border-radius: 8px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.2);
  padding: 3rem;
  width: 100%;
  max-width: 400px;
}

.login-header {
  text-align: center;
  margin-bottom: 2rem;
}

.login-header h1 {
  color: #2c3e50;
  margin-bottom: 0.5rem;
  font-size: 2rem;
}

.login-header p {
  color: #7f8c8d;
  margin: 0;
}

.login-form {
  margin-bottom: 2rem;
}

.login-btn {
  width: 100%;
  padding: 1rem;
  font-size: 1.1rem;
  margin-top: 1rem;
}

.login-btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.demo-credentials {
  border-top: 1px solid #eee;
  padding-top: 2rem;
  text-align: center;
}

.demo-credentials h4 {
  color: #2c3e50;
  margin-bottom: 1rem;
  font-size: 1.1rem;
}

.demo-credentials p {
  margin: 0.5rem 0;
  color: #7f8c8d;
  font-size: 0.9rem;
}

.demo-btn {
  margin-top: 1rem;
  padding: 0.5rem 1rem;
  font-size: 0.9rem;
}

@media (max-width: 480px) {
  .login-container {
    padding: 1rem;
  }
  
  .login-card {
    padding: 2rem;
  }
  
  .login-header h1 {
    font-size: 1.5rem;
  }
}
</style>

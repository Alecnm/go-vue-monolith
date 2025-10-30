import { defineStore } from 'pinia'
import axios from 'axios'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: localStorage.getItem('token') || null,
    refreshToken: localStorage.getItem('refreshToken') || null,
    isLoading: false
  }),

  getters: {
    isAuthenticated: (state) => !!state.token && !!state.user,
    getUser: (state) => state.user,
    getToken: (state) => state.token
  },

  actions: {
    // Initialize auth state on app startup
    async initAuth() {
      if (this.token) {
        this.setAuthHeader(this.token)
        try {
          await this.fetchUser()
        } catch (error) {
          console.warn('Failed to fetch user on init:', error)
          this.clearAuth()
        }
      }
    },

    // Login action
    async login(email, password) {
      this.isLoading = true
      try {
        const response = await axios.post('/api/auth/login', {
          email,
          password
        })

        const { user, token, refresh_token } = response.data.data

        this.user = user
        this.token = token
        this.refreshToken = refresh_token

        // Store in localStorage
        localStorage.setItem('token', token)
        localStorage.setItem('refreshToken', refresh_token)

        // Set axios default header
        this.setAuthHeader(token)

        return response.data
      } catch (error) {
        const message = error.response?.data?.error || 'Login failed'
        throw new Error(message)
      } finally {
        this.isLoading = false
      }
    },

    // Logout action
    async logout() {
      this.isLoading = true
      try {
        // Call logout endpoint if token exists
        if (this.token) {
          await axios.post('/api/auth/logout')
        }
      } catch (error) {
        console.warn('Logout API call failed:', error)
      } finally {
        this.clearAuth()
        this.isLoading = false
      }
    },

    // Fetch current user
    async fetchUser() {
      if (!this.token) {
        throw new Error('No token available')
      }

      try {
        const response = await axios.get('/api/auth/me')
        this.user = response.data.data
        return this.user
      } catch (error) {
        console.error('Failed to fetch user:', error)
        throw error
      }
    },

    // Refresh token
    async refreshAccessToken() {
      if (!this.refreshToken) {
        throw new Error('No refresh token available')
      }

      try {
        const response = await axios.post('/api/auth/refresh', {
          refresh_token: this.refreshToken
        })

        const { token, refresh_token } = response.data.data

        this.token = token
        this.refreshToken = refresh_token

        localStorage.setItem('token', token)
        localStorage.setItem('refreshToken', refresh_token)

        this.setAuthHeader(token)

        return token
      } catch (error) {
        console.error('Token refresh failed:', error)
        this.clearAuth()
        throw error
      }
    },

    // Helper methods
    setAuthHeader(token) {
      if (token) {
        axios.defaults.headers.common['Authorization'] = `Bearer ${token}`
      } else {
        delete axios.defaults.headers.common['Authorization']
      }
    },

    clearAuth() {
      this.user = null
      this.token = null
      this.refreshToken = null
      
      localStorage.removeItem('token')
      localStorage.removeItem('refreshToken')
      
      this.setAuthHeader(null)
    }
  }
})

// Setup axios interceptors for automatic token refresh
let isRefreshing = false
let failedQueue = []

const processQueue = (error, token = null) => {
  failedQueue.forEach(prom => {
    if (error) {
      prom.reject(error)
    } else {
      prom.resolve(token)
    }
  })
  
  failedQueue = []
}

// Response interceptor for handling token expiry
axios.interceptors.response.use(
  (response) => response,
  async (error) => {
    const original = error.config

    if (error.response?.status === 401 && !original._retry) {
      if (isRefreshing) {
        return new Promise((resolve, reject) => {
          failedQueue.push({ resolve, reject })
        }).then(token => {
          original.headers['Authorization'] = `Bearer ${token}`
          return axios(original)
        }).catch(err => {
          return Promise.reject(err)
        })
      }

      original._retry = true
      isRefreshing = true

      try {
        const authStore = useAuthStore()
        const token = await authStore.refreshAccessToken()
        processQueue(null, token)
        original.headers['Authorization'] = `Bearer ${token}`
        return axios(original)
      } catch (refreshError) {
        processQueue(refreshError, null)
        const authStore = useAuthStore()
        authStore.clearAuth()
        window.location.href = '/login'
        return Promise.reject(refreshError)
      } finally {
        isRefreshing = false
      }
    }

    return Promise.reject(error)
  }
)

package main

// Example service and handler templates

// Template for example service
const exampleServiceTemplate = `package services

import (
	"{{.ModuleName}}/internal/models"

	"gorm.io/gorm"
)

// ExampleService handles business logic for examples
type ExampleService struct {
	db *gorm.DB
}

// NewExampleService creates a new example service
func NewExampleService(db *gorm.DB) *ExampleService {
	return &ExampleService{
		db: db,
	}
}

// Create creates a new example
func (s *ExampleService) Create(example *models.ExampleEntity) error {
	return s.db.Create(example).Error
}

// GetByID retrieves an example by ID
func (s *ExampleService) GetByID(id uint{{if .IncludeAuth}}, userID uint{{end}}) (*models.ExampleEntity, error) {
	var example models.ExampleEntity
	query := s.db{{if .IncludeAuth}}.Where("user_id = ?", userID){{end}}
	
	if err := query.Preload("User").First(&example, id).Error; err != nil {
		return nil, err
	}
	
	return &example, nil
}

// GetAll retrieves all examples with pagination and search
func (s *ExampleService) GetAll(page, limit int, search string{{if .IncludeAuth}}, userID uint{{end}}) ([]models.ExampleEntity, int64, error) {
	var examples []models.ExampleEntity
	var total int64

	query := s.db.Model(&models.ExampleEntity{}){{if .IncludeAuth}}
	query = query.Where("user_id = ?", userID){{end}}

	// Apply search filter
	if search != "" {
		searchPattern := "%" + search + "%"
		query = query.Where("title LIKE ? OR description LIKE ?", searchPattern, searchPattern)
	}

	// Count total records
	if err := query.Count(&total).Error; err != nil {
		return nil, 0, err
	}

	// Apply pagination
	offset := (page - 1) * limit
	if err := query.Offset(offset).Limit(limit).Preload("User").Find(&examples).Error; err != nil {
		return nil, 0, err
	}

	return examples, total, nil
}

// Update updates an example
func (s *ExampleService) Update(example *models.ExampleEntity{{if .IncludeAuth}}, userID uint{{end}}) error {{{if .IncludeAuth}}
	// Verify ownership
	var existing models.ExampleEntity
	if err := s.db.Where("id = ? AND user_id = ?", example.ID, userID).First(&existing).Error; err != nil {
		return err
	}{{end}}
	
	return s.db.Save(example).Error
}

// Delete deletes an example
func (s *ExampleService) Delete(id uint{{if .IncludeAuth}}, userID uint{{end}}) error {{{if .IncludeAuth}}
	return s.db.Where("id = ? AND user_id = ?", id, userID).Delete(&models.ExampleEntity{}).Error{{else}}
	return s.db.Delete(&models.ExampleEntity{}, id).Error{{end}}
}
`

// Template for example handler
const exampleHandlerTemplate = `package handlers

import (
	"net/http"
	"strconv"

	"{{.ModuleName}}/internal/models"{{if .IncludeAuth}}
	"{{.ModuleName}}/internal/middleware"{{end}}
	"{{.ModuleName}}/internal/response"
	"{{.ModuleName}}/internal/services"

	"github.com/gin-gonic/gin"
)

// ExampleHandler handles HTTP requests for examples
type ExampleHandler struct {
	service *services.ExampleService
}

// NewExampleHandler creates a new example handler
func NewExampleHandler(service *services.ExampleService) *ExampleHandler {
	return &ExampleHandler{
		service: service,
	}
}

// CreateExampleRequest represents a request to create an example
type CreateExampleRequest struct {
	Title       string ` + "`" + `json:"title" binding:"required,min=1,max=100"` + "`" + `
	Description string ` + "`" + `json:"description" binding:"max=500"` + "`" + `
}

// UpdateExampleRequest represents a request to update an example
type UpdateExampleRequest struct {
	Title       string ` + "`" + `json:"title" binding:"required,min=1,max=100"` + "`" + `
	Description string ` + "`" + `json:"description" binding:"max=500"` + "`" + `
	Status      string ` + "`" + `json:"status" binding:"omitempty,oneof=active inactive"` + "`" + `
}

// Create creates a new example
func (h *ExampleHandler) Create(c *gin.Context) {
	var req CreateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

{{if .IncludeAuth}}	// Get user ID from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "User ID not found in context")
		return
	}{{end}}

	example := &models.ExampleEntity{
		Title:       req.Title,
		Description: req.Description,
		Status:      "active",{{if .IncludeAuth}}
		UserID:      userID,{{end}}
	}

	if err := h.service.Create(example); err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, http.StatusCreated, example, "Example created successfully")
}

// GetAll retrieves all examples with pagination and search
func (h *ExampleHandler) GetAll(c *gin.Context) {
	// Parse query parameters
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
	search := c.Query("search")

	// Validate pagination parameters
	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

{{if .IncludeAuth}}	// Get user ID from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "User ID not found in context")
		return
	}

	examples, total, err := h.service.GetAll(page, limit, search, userID){{else}}
	examples, total, err := h.service.GetAll(page, limit, search){{end}}
	if err != nil {
		response.InternalServerError(c, err)
		return
	}

	response.PaginatedSuccess(c, examples, total, page, limit, "Examples retrieved successfully")
}

// GetByID retrieves an example by ID
func (h *ExampleHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid example ID")
		return
	}

{{if .IncludeAuth}}	// Get user ID from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "User ID not found in context")
		return
	}

	example, err := h.service.GetByID(uint(id), userID){{else}}
	example, err := h.service.GetByID(uint(id)){{end}}
	if err != nil {
		response.NotFound(c, "Example not found")
		return
	}

	response.Success(c, http.StatusOK, example, "Example retrieved successfully")
}

// Update updates an example
func (h *ExampleHandler) Update(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid example ID")
		return
	}

	var req UpdateExampleRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.ValidationError(c, err)
		return
	}

{{if .IncludeAuth}}	// Get user ID from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "User ID not found in context")
		return
	}{{end}}

	example := &models.ExampleEntity{
		BaseModel:   models.BaseModel{ID: uint(id)},
		Title:       req.Title,
		Description: req.Description,
		Status:      req.Status,{{if .IncludeAuth}}
		UserID:      userID,{{end}}
	}

{{if .IncludeAuth}}	if err := h.service.Update(example, userID); err != nil {{{else}}
	if err := h.service.Update(example); err != nil {{{end}}
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, http.StatusOK, example, "Example updated successfully")
}

// Delete deletes an example
func (h *ExampleHandler) Delete(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.Error(c, http.StatusBadRequest, "Invalid example ID")
		return
	}

{{if .IncludeAuth}}	// Get user ID from context
	userID, exists := middleware.GetUserID(c)
	if !exists {
		response.Unauthorized(c, "User ID not found in context")
		return
	}

	if err := h.service.Delete(uint(id), userID); err != nil {{{else}}
	if err := h.service.Delete(uint(id)); err != nil {{{end}}
		response.InternalServerError(c, err)
		return
	}

	response.Success(c, http.StatusOK, nil, "Example deleted successfully")
}
`

// Frontend Vue component templates

// Template for Login.vue
const loginVueTemplate = `<template>
  <div class="login-container">
    <div class="login-card">
      <h2>{{ isRegister ? 'Register' : 'Login' }}</h2>
      
      <form @submit.prevent="handleSubmit" class="login-form">
        <div v-if="isRegister" class="form-row">
          <div class="form-group">
            <label for="firstName">First Name</label>
            <input
              id="firstName"
              v-model="form.firstName"
              type="text"
              required
              class="form-input"
            />
          </div>
          <div class="form-group">
            <label for="lastName">Last Name</label>
            <input
              id="lastName"
              v-model="form.lastName"
              type="text"
              required
              class="form-input"
            />
          </div>
        </div>

        <div class="form-group">
          <label for="email">Email</label>
          <input
            id="email"
            v-model="form.email"
            type="email"
            required
            class="form-input"
          />
        </div>

        <div class="form-group">
          <label for="password">Password</label>
          <input
            id="password"
            v-model="form.password"
            type="password"
            required
            minlength="6"
            class="form-input"
          />
        </div>

        <button
          type="submit"
          :disabled="loading"
          class="submit-button"
        >
          {{ loading ? 'Loading...' : (isRegister ? 'Register' : 'Login') }}
        </button>
      </form>

      <div class="form-footer">
        <p>
          {{ isRegister ? 'Already have an account?' : "Don't have an account?" }}
          <button @click="isRegister = !isRegister" class="toggle-button">
            {{ isRegister ? 'Login' : 'Register' }}
          </button>
        </p>
      </div>

      <div v-if="error" class="error-message">
        {{ error }}
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive } from 'vue'
import { useRouter } from 'vue-router'
import { useAuthStore } from '../stores/auth.js'

const router = useRouter()
const authStore = useAuthStore()

const isRegister = ref(false)
const loading = ref(false)
const error = ref('')

const form = reactive({
  email: '',
  password: '',
  firstName: '',
  lastName: ''
})

const handleSubmit = async () => {
  loading.value = true
  error.value = ''

  try {
    if (isRegister.value) {
      await authStore.register({
        email: form.email,
        password: form.password,
        first_name: form.firstName,
        last_name: form.lastName
      })
    } else {
      await authStore.login({
        email: form.email,
        password: form.password
      })
    }
    
    router.push('/')
  } catch (err) {
    error.value = err.response?.data?.error || 'An error occurred'
  } finally {
    loading.value = false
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
  padding: 1rem;
}

.login-card {
  background: white;
  padding: 2rem;
  border-radius: 12px;
  box-shadow: 0 10px 25px rgba(0, 0, 0, 0.1);
  width: 100%;
  max-width: 400px;
}

.login-card h2 {
  text-align: center;
  margin-bottom: 2rem;
  color: #2c3e50;
  font-size: 2rem;
}

.login-form {
  display: flex;
  flex-direction: column;
  gap: 1.5rem;
}

.form-row {
  display: grid;
  grid-template-columns: 1fr 1fr;
  gap: 1rem;
}

.form-group {
  display: flex;
  flex-direction: column;
}

.form-group label {
  margin-bottom: 0.5rem;
  color: #555;
  font-weight: 500;
}

.form-input {
  padding: 0.75rem;
  border: 2px solid #e1e8ed;
  border-radius: 8px;
  font-size: 1rem;
  transition: border-color 0.3s ease;
}

.form-input:focus {
  outline: none;
  border-color: #667eea;
}

.submit-button {
  background: linear-gradient(135deg, #667eea 0%, #764ba2 100%);
  color: white;
  padding: 0.75rem;
  border: none;
  border-radius: 8px;
  font-size: 1rem;
  font-weight: 600;
  cursor: pointer;
  transition: transform 0.2s ease;
}

.submit-button:hover:not(:disabled) {
  transform: translateY(-2px);
}

.submit-button:disabled {
  opacity: 0.7;
  cursor: not-allowed;
}

.form-footer {
  text-align: center;
  margin-top: 1.5rem;
}

.toggle-button {
  background: none;
  border: none;
  color: #667eea;
  cursor: pointer;
  font-weight: 500;
  text-decoration: underline;
}

.error-message {
  background-color: #fee;
  color: #c33;
  padding: 0.75rem;
  border-radius: 8px;
  margin-top: 1rem;
  text-align: center;
}

@media (max-width: 480px) {
  .form-row {
    grid-template-columns: 1fr;
  }
}
</style>
`

// Template for auth store
const authStoreTemplate = `import { defineStore } from 'pinia'
import axios from 'axios'

export const useAuthStore = defineStore('auth', {
  state: () => ({
    user: null,
    token: localStorage.getItem('token'),
    refreshToken: localStorage.getItem('refreshToken'),
    isAuthenticated: !!localStorage.getItem('token')
  }),

  actions: {
    async login(credentials) {
      try {
        const response = await axios.post('/api/auth/login', credentials)
        const { user, access_token, refresh_token } = response.data.data

        this.user = user
        this.token = access_token
        this.refreshToken = refresh_token
        this.isAuthenticated = true

        localStorage.setItem('token', access_token)
        localStorage.setItem('refreshToken', refresh_token)
        axios.defaults.headers.common['Authorization'] = ` + "`Bearer ${access_token}`" + `

        return response.data
      } catch (error) {
        this.logout()
        throw error
      }
    },

    async register(userData) {
      try {
        const response = await axios.post('/api/auth/register', userData)
        const { user, access_token, refresh_token } = response.data.data

        this.user = user
        this.token = access_token
        this.refreshToken = refresh_token
        this.isAuthenticated = true

        localStorage.setItem('token', access_token)
        localStorage.setItem('refreshToken', refresh_token)
        axios.defaults.headers.common['Authorization'] = ` + "`Bearer ${access_token}`" + `

        return response.data
      } catch (error) {
        this.logout()
        throw error
      }
    },

    async refreshAuthToken() {
      try {
        const response = await axios.post('/api/auth/refresh', {
          refresh_token: this.refreshToken
        })
        const { access_token, refresh_token } = response.data.data

        this.token = access_token
        this.refreshToken = refresh_token

        localStorage.setItem('token', access_token)
        localStorage.setItem('refreshToken', refresh_token)
        axios.defaults.headers.common['Authorization'] = ` + "`Bearer ${access_token}`" + `

        return response.data
      } catch (error) {
        this.logout()
        throw error
      }
    },

    logout() {
      this.user = null
      this.token = null
      this.refreshToken = null
      this.isAuthenticated = false

      localStorage.removeItem('token')
      localStorage.removeItem('refreshToken')
      delete axios.defaults.headers.common['Authorization']
    },

    initializeAuth() {
      const token = localStorage.getItem('token')
      if (token) {
        this.token = token
        this.refreshToken = localStorage.getItem('refreshToken')
        this.isAuthenticated = true
        axios.defaults.headers.common['Authorization'] = ` + "`Bearer ${token}`" + `
      }
    }
  }
})

// Initialize auth state when the store is created
const authStore = useAuthStore()
authStore.initializeAuth()

// Add request interceptor to handle token refresh
axios.interceptors.response.use(
  (response) => response,
  async (error) => {
    const originalRequest = error.config

    if (error.response?.status === 401 && !originalRequest._retry) {
      originalRequest._retry = true

      try {
        await authStore.refreshAuthToken()
        originalRequest.headers.Authorization = ` + "`Bearer ${authStore.token}`" + `
        return axios(originalRequest)
      } catch (refreshError) {
        authStore.logout()
        window.location.href = '/login'
        return Promise.reject(refreshError)
      }
    }

    return Promise.reject(error)
  }
)
`

// Template for Examples.vue
const examplesVueTemplate = `<template>
  <div class="examples">
    <div class="examples-header">
      <h1>Examples</h1>
      <button @click="showCreateModal = true" class="btn btn-primary">
        Create Example
      </button>
    </div>

    <div class="search-bar">
      <input
        v-model="searchQuery"
        @input="debounceSearch"
        placeholder="Search examples..."
        class="search-input"
      />
    </div>

    <div v-if="loading" class="loading">
      Loading examples...
    </div>

    <div v-else-if="examples.length === 0" class="empty-state">
      <h3>No examples found</h3>
      <p>Create your first example to get started!</p>
    </div>

    <div v-else class="examples-grid">
      <div
        v-for="example in examples"
        :key="example.id"
        class="example-card"
      >
        <div class="example-header">
          <h3>{{ example.title }}</h3>
          <div class="example-actions">
            <button @click="editExample(example)" class="btn btn-sm btn-secondary">
              Edit
            </button>
            <button @click="deleteExample(example.id)" class="btn btn-sm btn-danger">
              Delete
            </button>
          </div>
        </div>
        <p class="example-description">{{ example.description }}</p>
        <div class="example-meta">
          <span class="status" :class="example.status">{{ example.status }}</span>
          <span class="date">{{ formatDate(example.created_at) }}</span>
        </div>
      </div>
    </div>

    <div v-if="totalPages > 1" class="pagination">
      <button
        @click="changePage(currentPage - 1)"
        :disabled="currentPage === 1"
        class="btn btn-secondary"
      >
        Previous
      </button>
      <span class="page-info">
        Page {{ currentPage }} of {{ totalPages }}
      </span>
      <button
        @click="changePage(currentPage + 1)"
        :disabled="currentPage === totalPages"
        class="btn btn-secondary"
      >
        Next
      </button>
    </div>

    <!-- Create/Edit Modal -->
    <div v-if="showCreateModal || showEditModal" class="modal-overlay" @click="closeModal">
      <div class="modal" @click.stop>
        <div class="modal-header">
          <h2>{{ showEditModal ? 'Edit' : 'Create' }} Example</h2>
          <button @click="closeModal" class="close-button">&times;</button>
        </div>
        <form @submit.prevent="saveExample" class="modal-form">
          <div class="form-group">
            <label for="title">Title</label>
            <input
              id="title"
              v-model="formData.title"
              type="text"
              required
              class="form-input"
            />
          </div>
          <div class="form-group">
            <label for="description">Description</label>
            <textarea
              id="description"
              v-model="formData.description"
              rows="4"
              class="form-input"
            ></textarea>
          </div>
          <div v-if="showEditModal" class="form-group">
            <label for="status">Status</label>
            <select id="status" v-model="formData.status" class="form-input">
              <option value="active">Active</option>
              <option value="inactive">Inactive</option>
            </select>
          </div>
          <div class="modal-actions">
            <button type="button" @click="closeModal" class="btn btn-secondary">
              Cancel
            </button>
            <button type="submit" :disabled="saving" class="btn btn-primary">
              {{ saving ? 'Saving...' : 'Save' }}
            </button>
          </div>
        </form>
      </div>
    </div>
  </div>
</template>

<script setup>
import { ref, reactive, onMounted, computed } from 'vue'
import axios from 'axios'

const examples = ref([])
const loading = ref(false)
const saving = ref(false)
const currentPage = ref(1)
const totalItems = ref(0)
const itemsPerPage = 10
const searchQuery = ref('')
const searchTimeout = ref(null)

const showCreateModal = ref(false)
const showEditModal = ref(false)
const editingExample = ref(null)

const formData = reactive({
  title: '',
  description: '',
  status: 'active'
})

const totalPages = computed(() => Math.ceil(totalItems.value / itemsPerPage))

const loadExamples = async () => {
  loading.value = true
  try {
    const params = {
      page: currentPage.value,
      limit: itemsPerPage,
      search: searchQuery.value
    }
    
    const response = await axios.get('/api/examples', { params })
    examples.value = response.data.data
    totalItems.value = response.data.total
  } catch (error) {
    console.error('Error loading examples:', error)
  } finally {
    loading.value = false
  }
}

const debounceSearch = () => {
  if (searchTimeout.value) {
    clearTimeout(searchTimeout.value)
  }
  searchTimeout.value = setTimeout(() => {
    currentPage.value = 1
    loadExamples()
  }, 300)
}

const changePage = (page) => {
  currentPage.value = page
  loadExamples()
}

const editExample = (example) => {
  editingExample.value = example
  formData.title = example.title
  formData.description = example.description
  formData.status = example.status
  showEditModal.value = true
}

const saveExample = async () => {
  saving.value = true
  try {
    if (showEditModal.value) {
      await axios.put(` + "`/api/examples/${editingExample.value.id}`" + `, formData)
    } else {
      await axios.post('/api/examples', formData)
    }
    
    closeModal()
    loadExamples()
  } catch (error) {
    console.error('Error saving example:', error)
  } finally {
    saving.value = false
  }
}

const deleteExample = async (id) => {
  if (confirm('Are you sure you want to delete this example?')) {
    try {
      await axios.delete(` + "`/api/examples/${id}`" + `)
      loadExamples()
    } catch (error) {
      console.error('Error deleting example:', error)
    }
  }
}

const closeModal = () => {
  showCreateModal.value = false
  showEditModal.value = false
  editingExample.value = null
  formData.title = ''
  formData.description = ''
  formData.status = 'active'
}

const formatDate = (dateString) => {
  return new Date(dateString).toLocaleDateString()
}

onMounted(() => {
  loadExamples()
})
</script>

<style scoped>
.examples {
  max-width: 1200px;
  margin: 0 auto;
  padding: 2rem;
}

.examples-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.examples-header h1 {
  margin: 0;
  color: #2c3e50;
}

.search-bar {
  margin-bottom: 2rem;
}

.search-input {
  width: 100%;
  max-width: 400px;
  padding: 0.75rem;
  border: 2px solid #e1e8ed;
  border-radius: 8px;
  font-size: 1rem;
}

.search-input:focus {
  outline: none;
  border-color: #667eea;
}

.loading {
  text-align: center;
  padding: 2rem;
  color: #7f8c8d;
}

.empty-state {
  text-align: center;
  padding: 4rem 2rem;
  color: #7f8c8d;
}

.examples-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1.5rem;
  margin-bottom: 2rem;
}

.example-card {
  background: white;
  border: 1px solid #e1e8ed;
  border-radius: 12px;
  padding: 1.5rem;
  box-shadow: 0 2px 4px rgba(0, 0, 0, 0.1);
  transition: transform 0.2s ease;
}

.example-card:hover {
  transform: translateY(-2px);
}

.example-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1rem;
}

.example-header h3 {
  margin: 0;
  color: #2c3e50;
  flex: 1;
}

.example-actions {
  display: flex;
  gap: 0.5rem;
}

.example-description {
  color: #7f8c8d;
  margin-bottom: 1rem;
  line-height: 1.5;
}

.example-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  font-size: 0.875rem;
}

.status {
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-weight: 500;
  text-transform: uppercase;
  font-size: 0.75rem;
}

.status.active {
  background-color: #d4edda;
  color: #155724;
}

.status.inactive {
  background-color: #f8d7da;
  color: #721c24;
}

.date {
  color: #7f8c8d;
}

.pagination {
  display: flex;
  justify-content: center;
  align-items: center;
  gap: 1rem;
}

.page-info {
  color: #7f8c8d;
}

.btn {
  padding: 0.5rem 1rem;
  border: none;
  border-radius: 6px;
  cursor: pointer;
  font-weight: 500;
  transition: all 0.2s ease;
  text-decoration: none;
  display: inline-block;
}

.btn-primary {
  background-color: #667eea;
  color: white;
}

.btn-primary:hover {
  background-color: #5a6fd8;
}

.btn-secondary {
  background-color: #6c757d;
  color: white;
}

.btn-secondary:hover {
  background-color: #5a6268;
}

.btn-danger {
  background-color: #e74c3c;
  color: white;
}

.btn-danger:hover {
  background-color: #c0392b;
}

.btn-sm {
  padding: 0.25rem 0.5rem;
  font-size: 0.875rem;
}

.btn:disabled {
  opacity: 0.6;
  cursor: not-allowed;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background-color: rgba(0, 0, 0, 0.5);
  display: flex;
  align-items: center;
  justify-content: center;
  z-index: 1000;
}

.modal {
  background: white;
  border-radius: 12px;
  width: 90%;
  max-width: 500px;
  max-height: 80vh;
  overflow-y: auto;
}

.modal-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  padding: 1.5rem;
  border-bottom: 1px solid #e1e8ed;
}

.modal-header h2 {
  margin: 0;
  color: #2c3e50;
}

.close-button {
  background: none;
  border: none;
  font-size: 1.5rem;
  cursor: pointer;
  color: #7f8c8d;
}

.modal-form {
  padding: 1.5rem;
}

.form-group {
  margin-bottom: 1.5rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  color: #555;
  font-weight: 500;
}

.form-input {
  width: 100%;
  padding: 0.75rem;
  border: 2px solid #e1e8ed;
  border-radius: 8px;
  font-size: 1rem;
  transition: border-color 0.3s ease;
  box-sizing: border-box;
}

.form-input:focus {
  outline: none;
  border-color: #667eea;
}

.modal-actions {
  display: flex;
  justify-content: flex-end;
  gap: 1rem;
  margin-top: 2rem;
}

@media (max-width: 768px) {
  .examples {
    padding: 1rem;
  }
  
  .examples-header {
    flex-direction: column;
    gap: 1rem;
    align-items: stretch;
  }
  
  .examples-grid {
    grid-template-columns: 1fr;
  }
  
  .example-header {
    flex-direction: column;
    gap: 1rem;
  }
  
  .example-actions {
    align-self: flex-start;
  }
}
</style>
`
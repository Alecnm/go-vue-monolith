<template>
  <div class="users">
    <div class="page-header">
      <h1>Users Management</h1>
      <button @click="showCreateForm = true" class="btn btn-primary">Add New User</button>
    </div>

    <!-- Create User Form -->
    <div v-if="showCreateForm" class="modal-overlay" @click="closeCreateForm">
      <div class="modal-content" @click.stop>
        <h2>Create New User</h2>
        <form @submit.prevent="createUser">
          <div class="form-group">
            <label for="name">Name:</label>
            <input
              type="text"
              id="name"
              v-model="newUser.name"
              required
              class="form-input"
            />
          </div>
          <div class="form-group">
            <label for="email">Email:</label>
            <input
              type="email"
              id="email"
              v-model="newUser.email"
              required
              class="form-input"
            />
          </div>
          <div class="form-actions">
            <button type="button" @click="closeCreateForm" class="btn btn-secondary">
              Cancel
            </button>
            <button type="submit" class="btn btn-primary">Create User</button>
          </div>
        </form>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="loading">
      <p>Loading users...</p>
    </div>

    <!-- Users List -->
    <div v-else class="users-grid">
      <div v-for="user in users" :key="user.id" class="user-card">
        <div class="user-header">
          <h3>{{ user.name }}</h3>
          <span class="user-id">#{{ user.id }}</span>
        </div>
        <div class="user-details">
          <p><strong>Email:</strong> {{ user.email }}</p>
          <p><strong>Created:</strong> {{ user.created }}</p>
        </div>
        <div class="user-actions">
          <button @click="viewUser(user.id)" class="btn btn-small">View Details</button>
        </div>
      </div>
    </div>

    <!-- User Details Modal -->
    <div v-if="selectedUser" class="modal-overlay" @click="closeUserDetails">
      <div class="modal-content" @click.stop>
        <h2>User Details</h2>
        <div class="user-details-full">
          <p><strong>ID:</strong> {{ selectedUser.id }}</p>
          <p><strong>Name:</strong> {{ selectedUser.name }}</p>
          <p><strong>Email:</strong> {{ selectedUser.email }}</p>
          <p><strong>Created:</strong> {{ selectedUser.created }}</p>
        </div>
        <div class="form-actions">
          <button @click="closeUserDetails" class="btn btn-primary">Close</button>
        </div>
      </div>
    </div>

    <!-- Error Message -->
    <div v-if="error" class="error-message">
      <p>{{ error }}</p>
    </div>
  </div>
</template>

<script>
import axios from 'axios'

export default {
  name: 'Users',
  data() {
    return {
      users: [],
      loading: true,
      error: null,
      showCreateForm: false,
      selectedUser: null,
      newUser: {
        name: '',
        email: ''
      }
    }
  },
  async mounted() {
    await this.fetchUsers()
  },
  methods: {
    async fetchUsers() {
      try {
        this.loading = true
        const response = await axios.get('/api/users')
        this.users = response.data.data
        this.error = null
      } catch (error) {
        this.error = 'Failed to fetch users: ' + error.message
        console.error('Error fetching users:', error)
      } finally {
        this.loading = false
      }
    },
    async viewUser(userId) {
      try {
        const response = await axios.get(`/api/users/${userId}`)
        this.selectedUser = response.data.data
      } catch (error) {
        this.error = 'Failed to fetch user details: ' + error.message
        console.error('Error fetching user:', error)
      }
    },
    async createUser() {
      try {
        const response = await axios.post('/api/users', this.newUser)
        this.users.push(response.data.data)
        this.closeCreateForm()
        this.resetNewUser()
      } catch (error) {
        this.error = 'Failed to create user: ' + error.message
        console.error('Error creating user:', error)
      }
    },
    closeCreateForm() {
      this.showCreateForm = false
      this.resetNewUser()
    },
    closeUserDetails() {
      this.selectedUser = null
    },
    resetNewUser() {
      this.newUser = {
        name: '',
        email: ''
      }
    }
  }
}
</script>

<style scoped>
.users {
  padding: 2rem 0;
}

.page-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 2rem;
}

.page-header h1 {
  color: #2c3e50;
  margin: 0;
}

.users-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(300px, 1fr));
  gap: 1.5rem;
}

.user-card {
  background: white;
  border-radius: 8px;
  padding: 1.5rem;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  border-left: 4px solid #3498db;
}

.user-header {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin-bottom: 1rem;
}

.user-header h3 {
  margin: 0;
  color: #2c3e50;
}

.user-id {
  background: #ecf0f1;
  color: #7f8c8d;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.875rem;
}

.user-details p {
  margin: 0.5rem 0;
  color: #5a6c7d;
}

.user-actions {
  margin-top: 1rem;
  text-align: right;
}

.loading {
  text-align: center;
  padding: 2rem;
  color: #7f8c8d;
}

.error-message {
  background: #e74c3c;
  color: white;
  padding: 1rem;
  border-radius: 4px;
  margin: 1rem 0;
}

.modal-overlay {
  position: fixed;
  top: 0;
  left: 0;
  right: 0;
  bottom: 0;
  background: rgba(0, 0, 0, 0.5);
  display: flex;
  justify-content: center;
  align-items: center;
  z-index: 1000;
}

.modal-content {
  background: white;
  padding: 2rem;
  border-radius: 8px;
  max-width: 500px;
  width: 90%;
  max-height: 80vh;
  overflow-y: auto;
}

.form-group {
  margin-bottom: 1rem;
}

.form-group label {
  display: block;
  margin-bottom: 0.5rem;
  color: #2c3e50;
  font-weight: 500;
}

.form-input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
}

.form-input:focus {
  outline: none;
  border-color: #3498db;
}

.form-actions {
  display: flex;
  gap: 1rem;
  justify-content: flex-end;
  margin-top: 1.5rem;
}

.btn {
  padding: 0.75rem 1.5rem;
  border: none;
  border-radius: 4px;
  cursor: pointer;
  font-size: 1rem;
  transition: background-color 0.3s;
}

.btn-primary {
  background: #3498db;
  color: white;
}

.btn-primary:hover {
  background: #2980b9;
}

.btn-secondary {
  background: #95a5a6;
  color: white;
}

.btn-secondary:hover {
  background: #7f8c8d;
}

.btn-small {
  padding: 0.5rem 1rem;
  font-size: 0.875rem;
}

.user-details-full p {
  margin: 1rem 0;
  padding: 0.5rem;
  background: #f8f9fa;
  border-radius: 4px;
}
</style>
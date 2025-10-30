<template>
  <div class="products">
    <div class="page-header">
      <h1>Products Catalog</h1>
      <button @click="showCreateForm = true" class="btn btn-primary">Add New Product</button>
    </div>

    <!-- Create Product Form -->
    <div v-if="showCreateForm" class="modal-overlay" @click="closeCreateForm">
      <div class="modal-content" @click.stop>
        <h2>Create New Product</h2>
        <form @submit.prevent="createProduct">
          <div class="form-group">
            <label for="name">Name:</label>
            <input
              type="text"
              id="name"
              v-model="newProduct.name"
              required
              class="form-input"
            />
          </div>
          <div class="form-group">
            <label for="description">Description:</label>
            <textarea
              id="description"
              v-model="newProduct.description"
              required
              class="form-input"
              rows="3"
            ></textarea>
          </div>
          <div class="form-group">
            <label for="price">Price:</label>
            <input
              type="number"
              id="price"
              v-model.number="newProduct.price"
              step="0.01"
              min="0"
              required
              class="form-input"
            />
          </div>
          <div class="form-group">
            <label class="checkbox-label">
              <input
                type="checkbox"
                v-model="newProduct.in_stock"
                class="checkbox-input"
              />
              In Stock
            </label>
          </div>
          <div class="form-actions">
            <button type="button" @click="closeCreateForm" class="btn btn-secondary">
              Cancel
            </button>
            <button type="submit" class="btn btn-primary">Create Product</button>
          </div>
        </form>
      </div>
    </div>

    <!-- Loading State -->
    <div v-if="loading" class="loading">
      <p>Loading products...</p>
    </div>

    <!-- Products List -->
    <div v-else class="products-grid">
      <div v-for="product in products" :key="product.id" class="product-card">
        <div class="product-header">
          <h3>{{ product.name }}</h3>
          <span class="product-price">${{ product.price.toFixed(2) }}</span>
        </div>
        <div class="product-details">
          <p class="product-description">{{ product.description }}</p>
          <div class="product-meta">
            <span class="product-id">ID: #{{ product.id }}</span>
            <span
              :class="['stock-status', { 'in-stock': product.in_stock, 'out-of-stock': !product.in_stock }]"
            >
              {{ product.in_stock ? 'In Stock' : 'Out of Stock' }}
            </span>
          </div>
        </div>
        <div class="product-actions">
          <button @click="viewProduct(product.id)" class="btn btn-small">View Details</button>
        </div>
      </div>
    </div>

    <!-- Product Details Modal -->
    <div v-if="selectedProduct" class="modal-overlay" @click="closeProductDetails">
      <div class="modal-content" @click.stop>
        <h2>Product Details</h2>
        <div class="product-details-full">
          <div class="detail-row">
            <strong>ID:</strong> {{ selectedProduct.id }}
          </div>
          <div class="detail-row">
            <strong>Name:</strong> {{ selectedProduct.name }}
          </div>
          <div class="detail-row">
            <strong>Description:</strong> {{ selectedProduct.description }}
          </div>
          <div class="detail-row">
            <strong>Price:</strong> ${{ selectedProduct.price.toFixed(2) }}
          </div>
          <div class="detail-row">
            <strong>Status:</strong>
            <span
              :class="['stock-status', { 'in-stock': selectedProduct.in_stock, 'out-of-stock': !selectedProduct.in_stock }]"
            >
              {{ selectedProduct.in_stock ? 'In Stock' : 'Out of Stock' }}
            </span>
          </div>
        </div>
        <div class="form-actions">
          <button @click="closeProductDetails" class="btn btn-primary">Close</button>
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
  name: 'Products',
  data() {
    return {
      products: [],
      loading: true,
      error: null,
      showCreateForm: false,
      selectedProduct: null,
      newProduct: {
        name: '',
        description: '',
        price: 0,
        in_stock: true
      }
    }
  },
  async mounted() {
    await this.fetchProducts()
  },
  methods: {
    async fetchProducts() {
      try {
        this.loading = true
        const response = await axios.get('/api/products')
        this.products = response.data.data
        this.error = null
      } catch (error) {
        this.error = 'Failed to fetch products: ' + error.message
        console.error('Error fetching products:', error)
      } finally {
        this.loading = false
      }
    },
    async viewProduct(productId) {
      try {
        const response = await axios.get(`/api/products/${productId}`)
        this.selectedProduct = response.data.data
      } catch (error) {
        this.error = 'Failed to fetch product details: ' + error.message
        console.error('Error fetching product:', error)
      }
    },
    async createProduct() {
      try {
        const response = await axios.post('/api/products', this.newProduct)
        this.products.push(response.data.data)
        this.closeCreateForm()
        this.resetNewProduct()
      } catch (error) {
        this.error = 'Failed to create product: ' + error.message
        console.error('Error creating product:', error)
      }
    },
    closeCreateForm() {
      this.showCreateForm = false
      this.resetNewProduct()
    },
    closeProductDetails() {
      this.selectedProduct = null
    },
    resetNewProduct() {
      this.newProduct = {
        name: '',
        description: '',
        price: 0,
        in_stock: true
      }
    }
  }
}
</script>

<style scoped>
.products {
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

.products-grid {
  display: grid;
  grid-template-columns: repeat(auto-fill, minmax(350px, 1fr));
  gap: 1.5rem;
}

.product-card {
  background: white;
  border-radius: 8px;
  padding: 1.5rem;
  box-shadow: 0 4px 6px rgba(0, 0, 0, 0.1);
  border-left: 4px solid #27ae60;
}

.product-header {
  display: flex;
  justify-content: space-between;
  align-items: flex-start;
  margin-bottom: 1rem;
}

.product-header h3 {
  margin: 0;
  color: #2c3e50;
  flex: 1;
}

.product-price {
  background: #27ae60;
  color: white;
  padding: 0.5rem 1rem;
  border-radius: 20px;
  font-weight: bold;
  font-size: 1.1rem;
}

.product-description {
  color: #5a6c7d;
  margin: 1rem 0;
  line-height: 1.5;
}

.product-meta {
  display: flex;
  justify-content: space-between;
  align-items: center;
  margin: 1rem 0;
}

.product-id {
  background: #ecf0f1;
  color: #7f8c8d;
  padding: 0.25rem 0.5rem;
  border-radius: 4px;
  font-size: 0.875rem;
}

.stock-status {
  padding: 0.25rem 0.75rem;
  border-radius: 12px;
  font-size: 0.875rem;
  font-weight: 500;
}

.stock-status.in-stock {
  background: #d5f4e6;
  color: #27ae60;
}

.stock-status.out-of-stock {
  background: #fdeaea;
  color: #e74c3c;
}

.product-actions {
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
  max-width: 600px;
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

.checkbox-label {
  display: flex !important;
  align-items: center;
  gap: 0.5rem;
  cursor: pointer;
}

.form-input {
  width: 100%;
  padding: 0.75rem;
  border: 1px solid #ddd;
  border-radius: 4px;
  font-size: 1rem;
  font-family: inherit;
}

.form-input:focus {
  outline: none;
  border-color: #3498db;
}

.checkbox-input {
  width: auto !important;
  margin: 0;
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

.product-details-full {
  margin: 1rem 0;
}

.detail-row {
  margin: 1rem 0;
  padding: 0.75rem;
  background: #f8f9fa;
  border-radius: 4px;
  display: flex;
  align-items: center;
  gap: 0.5rem;
}

.detail-row strong {
  min-width: 120px;
  color: #2c3e50;
}
</style>
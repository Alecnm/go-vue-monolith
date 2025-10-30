# Go-Vue Framework Usage Guide

## 🚀 Quick Start Examples

### Example 1: Building a Blog Application

#### **Step 1: Generate Project**
```bash
cd cmd/generator
go build -o go-vue-generator.exe simple_main.go
./go-vue-generator.exe generate blog-app --module "github.com/mycompany/blog" --output "./projects"
cd projects/blog-app
```

#### **Step 2: Add Blog-Specific Models**
```go
// internal/models/blog_models.go
package models

type Article struct {
    BaseModel
    Title       string    `json:"title" gorm:"not null;index"`
    Slug        string    `json:"slug" gorm:"uniqueIndex;not null"`
    Content     string    `json:"content" gorm:"type:text"`
    Excerpt     string    `json:"excerpt" gorm:"size:255"`
    AuthorID    uint      `json:"author_id" gorm:"not null"`
    Author      User      `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
    CategoryID  uint      `json:"category_id"`
    Category    Category  `json:"category,omitempty" gorm:"foreignKey:CategoryID"`
    Tags        []Tag     `json:"tags,omitempty" gorm:"many2many:article_tags;"`
    Published   bool      `json:"published" gorm:"default:false"`
    PublishedAt *time.Time `json:"published_at,omitempty"`
    ViewCount   int       `json:"view_count" gorm:"default:0"`
    Featured    bool      `json:"featured" gorm:"default:false"`
}

type Category struct {
    BaseModel
    Name        string    `json:"name" gorm:"not null;uniqueIndex"`
    Slug        string    `json:"slug" gorm:"not null;uniqueIndex"`
    Description string    `json:"description"`
    Articles    []Article `json:"articles,omitempty" gorm:"foreignKey:CategoryID"`
}

type Tag struct {
    BaseModel
    Name     string    `json:"name" gorm:"not null;uniqueIndex"`
    Slug     string    `json:"slug" gorm:"not null;uniqueIndex"`
    Articles []Article `json:"articles,omitempty" gorm:"many2many:article_tags;"`
}

type Comment struct {
    BaseModel
    Content    string  `json:"content" gorm:"not null"`
    AuthorID   uint    `json:"author_id" gorm:"not null"`
    Author     User    `json:"author,omitempty" gorm:"foreignKey:AuthorID"`
    ArticleID  uint    `json:"article_id" gorm:"not null"`
    Article    Article `json:"article,omitempty" gorm:"foreignKey:ArticleID"`
    ParentID   *uint   `json:"parent_id,omitempty"`
    Parent     *Comment `json:"parent,omitempty" gorm:"foreignKey:ParentID"`
    Replies    []Comment `json:"replies,omitempty" gorm:"foreignKey:ParentID"`
    Approved   bool    `json:"approved" gorm:"default:true"`
}

// Table name methods
func (Article) TableName() string { return "articles" }
func (Category) TableName() string { return "categories" }
func (Tag) TableName() string { return "tags" }
func (Comment) TableName() string { return "comments" }
```

#### **Step 3: Create Article Service**
```go
// internal/services/article_service.go
package services

import (
    "errors"
    "strings"
    "time"
    
    "gorm.io/gorm"
    "github.com/gosimple/slug"
    
    "blog-app/internal/database"
    "blog-app/internal/models"
)

type ArticleService struct {
    db *gorm.DB
}

func NewArticleService(db ...*gorm.DB) *ArticleService {
    var dbConn *gorm.DB
    if len(db) > 0 {
        dbConn = db[0]
    } else {
        dbConn = database.GetDB()
    }
    return &ArticleService{db: dbConn}
}

type CreateArticleRequest struct {
    Title      string   `json:"title" binding:"required,min=5,max=200"`
    Content    string   `json:"content" binding:"required,min=100"`
    Excerpt    string   `json:"excerpt" binding:"max=255"`
    CategoryID uint     `json:"category_id" binding:"required"`
    Tags       []string `json:"tags"`
    Published  bool     `json:"published"`
}

type UpdateArticleRequest struct {
    Title      *string  `json:"title,omitempty" binding:"omitempty,min=5,max=200"`
    Content    *string  `json:"content,omitempty" binding:"omitempty,min=100"`
    Excerpt    *string  `json:"excerpt,omitempty" binding:"omitempty,max=255"`
    CategoryID *uint    `json:"category_id,omitempty"`
    Tags       []string `json:"tags,omitempty"`
    Published  *bool    `json:"published,omitempty"`
}

func (s *ArticleService) Create(authorID uint, req *CreateArticleRequest) (*models.Article, error) {
    // Generate slug from title
    articleSlug := slug.Make(req.Title)
    
    // Ensure slug is unique
    var count int64
    s.db.Model(&models.Article{}).Where("slug LIKE ?", articleSlug+"%").Count(&count)
    if count > 0 {
        articleSlug = fmt.Sprintf("%s-%d", articleSlug, count+1)
    }

    article := &models.Article{
        Title:      req.Title,
        Slug:       articleSlug,
        Content:    req.Content,
        Excerpt:    req.Excerpt,
        AuthorID:   authorID,
        CategoryID: req.CategoryID,
        Published:  req.Published,
    }

    if req.Published {
        now := time.Now()
        article.PublishedAt = &now
    }

    if err := s.db.Create(article).Error; err != nil {
        return nil, err
    }

    // Handle tags
    if len(req.Tags) > 0 {
        if err := s.attachTags(article.ID, req.Tags); err != nil {
            return nil, err
        }
    }

    return s.GetByID(article.ID)
}

func (s *ArticleService) GetPublished(page, limit int, categorySlug string) ([]models.Article, int64, error) {
    var articles []models.Article
    var total int64

    query := s.db.Model(&models.Article{}).Where("published = ?", true).
        Preload("Author").Preload("Category").Preload("Tags")

    if categorySlug != "" {
        query = query.Joins("JOIN categories ON articles.category_id = categories.id").
            Where("categories.slug = ?", categorySlug)
    }

    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    offset := (page - 1) * limit
    if err := query.Order("published_at DESC").Limit(limit).Offset(offset).Find(&articles).Error; err != nil {
        return nil, 0, err
    }

    return articles, total, nil
}

func (s *ArticleService) GetBySlug(slug string) (*models.Article, error) {
    var article models.Article
    if err := s.db.Where("slug = ? AND published = ?", slug, true).
        Preload("Author").Preload("Category").Preload("Tags").
        First(&article).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("article not found")
        }
        return nil, err
    }

    // Increment view count
    s.db.Model(&article).UpdateColumn("view_count", gorm.Expr("view_count + ?", 1))

    return &article, nil
}

func (s *ArticleService) Search(query string, page, limit int) ([]models.Article, int64, error) {
    var articles []models.Article
    var total int64

    searchQuery := s.db.Model(&models.Article{}).
        Where("published = ? AND (title LIKE ? OR content LIKE ? OR excerpt LIKE ?)", 
              true, "%"+query+"%", "%"+query+"%", "%"+query+"%").
        Preload("Author").Preload("Category").Preload("Tags")

    if err := searchQuery.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    offset := (page - 1) * limit
    if err := searchQuery.Order("published_at DESC").Limit(limit).Offset(offset).Find(&articles).Error; err != nil {
        return nil, 0, err
    }

    return articles, total, nil
}

func (s *ArticleService) attachTags(articleID uint, tagNames []string) error {
    var tags []models.Tag
    
    for _, name := range tagNames {
        tagSlug := slug.Make(name)
        var tag models.Tag
        
        // Find or create tag
        if err := s.db.Where("slug = ?", tagSlug).First(&tag).Error; err != nil {
            if errors.Is(err, gorm.ErrRecordNotFound) {
                tag = models.Tag{Name: name, Slug: tagSlug}
                if err := s.db.Create(&tag).Error; err != nil {
                    return err
                }
            } else {
                return err
            }
        }
        tags = append(tags, tag)
    }

    // Associate tags with article
    var article models.Article
    if err := s.db.First(&article, articleID).Error; err != nil {
        return err
    }

    return s.db.Model(&article).Association("Tags").Replace(tags)
}
```

#### **Step 4: Create Article Handler**
```go
// internal/handlers/article_handler.go
package handlers

import (
    "strconv"
    
    "github.com/gin-gonic/gin"
    
    "blog-app/internal/middleware"
    "blog-app/internal/services"
    "blog-app/pkg/response"
)

type ArticleHandler struct {
    articleService *services.ArticleService
}

func NewArticleHandler(articleService *services.ArticleService) *ArticleHandler {
    return &ArticleHandler{articleService: articleService}
}

// Public endpoints
func (h *ArticleHandler) GetPublished(c *gin.Context) {
    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))
    category := c.Query("category")

    if page < 1 { page = 1 }
    if limit < 1 || limit > 50 { limit = 10 }

    articles, total, err := h.articleService.GetPublished(page, limit, category)
    if err != nil {
        response.InternalError(c, "Failed to fetch articles")
        return
    }

    pagination := response.CalculatePagination(page, limit, int(total))
    response.Paginated(c, articles, pagination, "Articles retrieved successfully")
}

func (h *ArticleHandler) GetBySlug(c *gin.Context) {
    slug := c.Param("slug")
    
    article, err := h.articleService.GetBySlug(slug)
    if err != nil {
        if err.Error() == "article not found" {
            response.NotFound(c, "Article not found")
            return
        }
        response.InternalError(c, "Failed to fetch article")
        return
    }

    response.Success(c, article, "Article retrieved successfully")
}

func (h *ArticleHandler) Search(c *gin.Context) {
    query := c.Query("q")
    if query == "" {
        response.BadRequest(c, "Search query is required")
        return
    }

    page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
    limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

    if page < 1 { page = 1 }
    if limit < 1 || limit > 50 { limit = 10 }

    articles, total, err := h.articleService.Search(query, page, limit)
    if err != nil {
        response.InternalError(c, "Search failed")
        return
    }

    pagination := response.CalculatePagination(page, limit, int(total))
    response.Paginated(c, articles, pagination, "Search results")
}

// Admin endpoints (require authentication)
func (h *ArticleHandler) Create(c *gin.Context) {
    userID, exists := middleware.GetCurrentUserID(c)
    if !exists {
        response.Unauthorized(c, "Authentication required")
        return
    }

    var req services.CreateArticleRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        response.BadRequest(c, "Invalid request format")
        return
    }

    article, err := h.articleService.Create(userID, &req)
    if err != nil {
        response.InternalError(c, "Failed to create article")
        return
    }

    response.Created(c, article, "Article created successfully")
}
```

#### **Step 5: Setup Routes**
```go
// cmd/server/main.go (add to setupRoutes function)
func setupRoutes(r *gin.Engine, services *Services, authMiddleware *middleware.AuthMiddleware) {
    api := r.Group("/api")
    
    // Public blog routes
    blog := api.Group("/blog")
    {
        blog.GET("/articles", articleHandler.GetPublished)
        blog.GET("/articles/:slug", articleHandler.GetBySlug)
        blog.GET("/search", articleHandler.Search)
        blog.GET("/categories", categoryHandler.GetAll)
        blog.GET("/tags", tagHandler.GetAll)
    }
    
    // Admin routes (protected)
    admin := api.Group("/admin")
    admin.Use(authMiddleware.RequireAuth())
    {
        articles := admin.Group("/articles")
        {
            articles.POST("", articleHandler.Create)
            articles.GET("", articleHandler.GetAll)
            articles.GET("/:id", articleHandler.GetByID)
            articles.PUT("/:id", articleHandler.Update)
            articles.DELETE("/:id", articleHandler.Delete)
        }
    }
}
```

#### **Step 6: Frontend Components**
```vue
<!-- web/src/components/BlogList.vue -->
<template>
  <div class="blog-list">
    <div class="filters">
      <select v-model="selectedCategory" @change="fetchArticles">
        <option value="">All Categories</option>
        <option v-for="category in categories" :key="category.id" :value="category.slug">
          {{ category.name }}
        </option>
      </select>
      
      <input 
        v-model="searchQuery" 
        @input="debounceSearch"
        placeholder="Search articles..."
        class="search-input"
      />
    </div>

    <div class="articles-grid">
      <article v-for="article in articles" :key="article.id" class="article-card">
        <h2>
          <router-link :to="`/blog/${article.slug}`">
            {{ article.title }}
          </router-link>
        </h2>
        <p class="excerpt">{{ article.excerpt }}</p>
        <div class="meta">
          <span>By {{ article.author.first_name }} {{ article.author.last_name }}</span>
          <span>{{ formatDate(article.published_at) }}</span>
          <span>{{ article.view_count }} views</span>
        </div>
        <div class="tags">
          <span v-for="tag in article.tags" :key="tag.id" class="tag">
            {{ tag.name }}
          </span>
        </div>
      </article>
    </div>

    <div class="pagination">
      <button 
        v-if="pagination.has_prev" 
        @click="changePage(pagination.current_page - 1)"
      >
        Previous
      </button>
      <span>Page {{ pagination.current_page }} of {{ pagination.total_pages }}</span>
      <button 
        v-if="pagination.has_next" 
        @click="changePage(pagination.current_page + 1)"
      >
        Next
      </button>
    </div>
  </div>
</template>

<script>
import { ref, onMounted, watch } from 'vue'
import { useRouter, useRoute } from 'vue-router'
import { useBlogStore } from '@/stores/blog'

export default {
  name: 'BlogList',
  setup() {
    const blogStore = useBlogStore()
    const router = useRouter()
    const route = useRoute()

    const articles = ref([])
    const categories = ref([])
    const pagination = ref({})
    const selectedCategory = ref('')
    const searchQuery = ref('')
    const loading = ref(false)

    const fetchArticles = async (page = 1) => {
      loading.value = true
      try {
        const params = {
          page,
          limit: 10,
          ...(selectedCategory.value && { category: selectedCategory.value })
        }

        const response = await blogStore.getArticles(params)
        articles.value = response.data
        pagination.value = response.pagination
      } catch (error) {
        console.error('Failed to fetch articles:', error)
      } finally {
        loading.value = false
      }
    }

    const searchArticles = async () => {
      if (!searchQuery.value.trim()) {
        await fetchArticles()
        return
      }

      loading.value = true
      try {
        const response = await blogStore.searchArticles(searchQuery.value, 1, 10)
        articles.value = response.data
        pagination.value = response.pagination
      } catch (error) {
        console.error('Search failed:', error)
      } finally {
        loading.value = false
      }
    }

    const debounceSearch = (() => {
      let timeout
      return () => {
        clearTimeout(timeout)
        timeout = setTimeout(searchArticles, 500)
      }
    })()

    const changePage = (page) => {
      fetchArticles(page)
      window.scrollTo(0, 0)
    }

    const formatDate = (dateString) => {
      return new Date(dateString).toLocaleDateString('en-US', {
        year: 'numeric',
        month: 'long',
        day: 'numeric'
      })
    }

    onMounted(async () => {
      await Promise.all([
        fetchArticles(),
        blogStore.getCategories().then(response => {
          categories.value = response.data
        })
      ])
    })

    return {
      articles,
      categories,
      pagination,
      selectedCategory,
      searchQuery,
      loading,
      fetchArticles,
      changePage,
      formatDate,
      debounceSearch
    }
  }
}
</script>
```

---

### Example 2: E-commerce Application

#### **Step 1: E-commerce Models**
```go
// internal/models/ecommerce_models.go
type Product struct {
    BaseModel
    Name         string         `json:"name" gorm:"not null;index"`
    Slug         string         `json:"slug" gorm:"uniqueIndex;not null"`
    Description  string         `json:"description" gorm:"type:text"`
    Price        float64        `json:"price" gorm:"not null;type:decimal(10,2)"`
    ComparePrice *float64       `json:"compare_price,omitempty" gorm:"type:decimal(10,2)"`
    SKU          string         `json:"sku" gorm:"uniqueIndex"`
    CategoryID   uint           `json:"category_id"`
    Category     Category       `json:"category,omitempty"`
    Brand        string         `json:"brand"`
    Weight       float64        `json:"weight"`
    Dimensions   string         `json:"dimensions"`
    Stock        int            `json:"stock" gorm:"default:0"`
    Status       string         `json:"status" gorm:"default:'draft'"` // draft, active, archived
    Images       []ProductImage `json:"images,omitempty"`
    Variants     []ProductVariant `json:"variants,omitempty"`
    Reviews      []Review       `json:"reviews,omitempty"`
    Featured     bool           `json:"featured" gorm:"default:false"`
    SEOTitle     string         `json:"seo_title"`
    SEODescription string       `json:"seo_description"`
}

type ProductImage struct {
    BaseModel
    ProductID uint   `json:"product_id" gorm:"not null"`
    URL       string `json:"url" gorm:"not null"`
    AltText   string `json:"alt_text"`
    Position  int    `json:"position" gorm:"default:0"`
}

type ProductVariant struct {
    BaseModel
    ProductID uint    `json:"product_id" gorm:"not null"`
    Title     string  `json:"title" gorm:"not null"`
    Price     float64 `json:"price" gorm:"type:decimal(10,2)"`
    SKU       string  `json:"sku" gorm:"uniqueIndex"`
    Stock     int     `json:"stock" gorm:"default:0"`
    Options   string  `json:"options"` // JSON field for variant options
}

type Order struct {
    BaseModel
    OrderNumber    string        `json:"order_number" gorm:"uniqueIndex;not null"`
    CustomerID     uint          `json:"customer_id" gorm:"not null"`
    Customer       User          `json:"customer,omitempty"`
    Status         string        `json:"status" gorm:"default:'pending'"` // pending, processing, shipped, delivered, cancelled
    PaymentStatus  string        `json:"payment_status" gorm:"default:'pending'"` // pending, paid, failed, refunded
    TotalAmount    float64       `json:"total_amount" gorm:"type:decimal(10,2)"`
    ShippingAmount float64       `json:"shipping_amount" gorm:"type:decimal(10,2)"`
    TaxAmount      float64       `json:"tax_amount" gorm:"type:decimal(10,2)"`
    Items          []OrderItem   `json:"items,omitempty"`
    ShippingAddress Address      `json:"shipping_address,omitempty"`
    BillingAddress  Address      `json:"billing_address,omitempty"`
    Notes          string        `json:"notes"`
    TrackingNumber string        `json:"tracking_number"`
    ShippedAt      *time.Time    `json:"shipped_at,omitempty"`
}

type OrderItem struct {
    BaseModel
    OrderID     uint    `json:"order_id" gorm:"not null"`
    ProductID   uint    `json:"product_id" gorm:"not null"`
    Product     Product `json:"product,omitempty"`
    VariantID   *uint   `json:"variant_id,omitempty"`
    Variant     *ProductVariant `json:"variant,omitempty"`
    Quantity    int     `json:"quantity" gorm:"not null"`
    Price       float64 `json:"price" gorm:"type:decimal(10,2)"`
    TotalPrice  float64 `json:"total_price" gorm:"type:decimal(10,2)"`
}

type Cart struct {
    BaseModel
    CustomerID uint       `json:"customer_id" gorm:"not null"`
    Items      []CartItem `json:"items,omitempty"`
}

type CartItem struct {
    BaseModel
    CartID    uint    `json:"cart_id" gorm:"not null"`
    ProductID uint    `json:"product_id" gorm:"not null"`
    Product   Product `json:"product,omitempty"`
    VariantID *uint   `json:"variant_id,omitempty"`
    Variant   *ProductVariant `json:"variant,omitempty"`
    Quantity  int     `json:"quantity" gorm:"not null"`
}

type Address struct {
    BaseModel
    CustomerID  uint   `json:"customer_id" gorm:"not null"`
    FirstName   string `json:"first_name" gorm:"not null"`
    LastName    string `json:"last_name" gorm:"not null"`
    Company     string `json:"company"`
    Address1    string `json:"address1" gorm:"not null"`
    Address2    string `json:"address2"`
    City        string `json:"city" gorm:"not null"`
    Province    string `json:"province" gorm:"not null"`
    PostalCode  string `json:"postal_code" gorm:"not null"`
    Country     string `json:"country" gorm:"not null"`
    Phone       string `json:"phone"`
    IsDefault   bool   `json:"is_default" gorm:"default:false"`
}

type Review struct {
    BaseModel
    ProductID uint   `json:"product_id" gorm:"not null"`
    CustomerID uint  `json:"customer_id" gorm:"not null"`
    Customer   User  `json:"customer,omitempty"`
    Rating     int   `json:"rating" gorm:"not null;check:rating >= 1 AND rating <= 5"`
    Title      string `json:"title"`
    Content    string `json:"content" gorm:"type:text"`
    Verified   bool  `json:"verified" gorm:"default:false"`
    Helpful    int   `json:"helpful" gorm:"default:0"`
}
```

#### **Step 2: Product Service**
```go
// internal/services/product_service.go
type ProductService struct {
    db *gorm.DB
}

func NewProductService(db ...*gorm.DB) *ProductService {
    var dbConn *gorm.DB
    if len(db) > 0 {
        dbConn = db[0]
    } else {
        dbConn = database.GetDB()
    }
    return &ProductService{db: dbConn}
}

type CreateProductRequest struct {
    Name        string                `json:"name" binding:"required,min=2,max=255"`
    Description string                `json:"description"`
    Price       float64               `json:"price" binding:"required,gt=0"`
    CategoryID  uint                  `json:"category_id" binding:"required"`
    Brand       string                `json:"brand"`
    SKU         string                `json:"sku" binding:"required"`
    Stock       int                   `json:"stock" binding:"gte=0"`
    Images      []CreateImageRequest  `json:"images"`
    Variants    []CreateVariantRequest `json:"variants"`
}

type CreateImageRequest struct {
    URL     string `json:"url" binding:"required,url"`
    AltText string `json:"alt_text"`
}

type CreateVariantRequest struct {
    Title   string  `json:"title" binding:"required"`
    Price   float64 `json:"price" binding:"required,gt=0"`
    SKU     string  `json:"sku" binding:"required"`
    Stock   int     `json:"stock" binding:"gte=0"`
    Options string  `json:"options"`
}

func (s *ProductService) Create(req *CreateProductRequest) (*models.Product, error) {
    // Generate slug
    productSlug := slug.Make(req.Name)
    
    // Ensure unique slug
    var count int64
    s.db.Model(&models.Product{}).Where("slug LIKE ?", productSlug+"%").Count(&count)
    if count > 0 {
        productSlug = fmt.Sprintf("%s-%d", productSlug, count+1)
    }

    product := &models.Product{
        Name:        req.Name,
        Slug:        productSlug,
        Description: req.Description,
        Price:       req.Price,
        CategoryID:  req.CategoryID,
        Brand:       req.Brand,
        SKU:         req.SKU,
        Stock:       req.Stock,
        Status:      "active",
    }

    if err := s.db.Create(product).Error; err != nil {
        return nil, err
    }

    // Add images
    for i, img := range req.Images {
        image := models.ProductImage{
            ProductID: product.ID,
            URL:       img.URL,
            AltText:   img.AltText,
            Position:  i,
        }
        s.db.Create(&image)
    }

    // Add variants
    for _, variant := range req.Variants {
        v := models.ProductVariant{
            ProductID: product.ID,
            Title:     variant.Title,
            Price:     variant.Price,
            SKU:       variant.SKU,
            Stock:     variant.Stock,
            Options:   variant.Options,
        }
        s.db.Create(&v)
    }

    return s.GetByID(product.ID)
}

func (s *ProductService) GetPublic(page, limit int, categoryID uint, brand string, minPrice, maxPrice float64) ([]models.Product, int64, error) {
    var products []models.Product
    var total int64

    query := s.db.Model(&models.Product{}).Where("status = ?", "active").
        Preload("Category").Preload("Images").Preload("Variants")

    if categoryID > 0 {
        query = query.Where("category_id = ?", categoryID)
    }

    if brand != "" {
        query = query.Where("brand = ?", brand)
    }

    if minPrice > 0 {
        query = query.Where("price >= ?", minPrice)
    }

    if maxPrice > 0 {
        query = query.Where("price <= ?", maxPrice)
    }

    if err := query.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    offset := (page - 1) * limit
    if err := query.Offset(offset).Limit(limit).Find(&products).Error; err != nil {
        return nil, 0, err
    }

    return products, total, nil
}

func (s *ProductService) GetBySlug(slug string) (*models.Product, error) {
    var product models.Product
    if err := s.db.Where("slug = ? AND status = ?", slug, "active").
        Preload("Category").Preload("Images").Preload("Variants").
        Preload("Reviews.Customer").First(&product).Error; err != nil {
        if errors.Is(err, gorm.ErrRecordNotFound) {
            return nil, errors.New("product not found")
        }
        return nil, err
    }
    return &product, nil
}

func (s *ProductService) Search(query string, page, limit int) ([]models.Product, int64, error) {
    var products []models.Product
    var total int64

    searchQuery := s.db.Model(&models.Product{}).
        Where("status = ? AND (name LIKE ? OR description LIKE ? OR brand LIKE ?)", 
              "active", "%"+query+"%", "%"+query+"%", "%"+query+"%").
        Preload("Category").Preload("Images")

    if err := searchQuery.Count(&total).Error; err != nil {
        return nil, 0, err
    }

    offset := (page - 1) * limit
    if err := searchQuery.Offset(offset).Limit(limit).Find(&products).Error; err != nil {
        return nil, 0, err
    }

    return products, total, nil
}
```

---

### Example 3: Task Management System

#### **Models for Task Management**
```go
// internal/models/task_models.go
type Project struct {
    BaseModel
    Name        string `json:"name" gorm:"not null"`
    Description string `json:"description" gorm:"type:text"`
    OwnerID     uint   `json:"owner_id" gorm:"not null"`
    Owner       User   `json:"owner,omitempty"`
    Status      string `json:"status" gorm:"default:'active'"` // active, archived, completed
    Priority    string `json:"priority" gorm:"default:'medium'"` // low, medium, high
    StartDate   *time.Time `json:"start_date,omitempty"`
    DueDate     *time.Time `json:"due_date,omitempty"`
    Color       string `json:"color" gorm:"default:'#3498db'"`
    Tasks       []Task `json:"tasks,omitempty"`
    Members     []User `json:"members,omitempty" gorm:"many2many:project_members;"`
}

type Task struct {
    BaseModel
    Title       string     `json:"title" gorm:"not null"`
    Description string     `json:"description" gorm:"type:text"`
    ProjectID   uint       `json:"project_id" gorm:"not null"`
    Project     Project    `json:"project,omitempty"`
    AssigneeID  *uint      `json:"assignee_id,omitempty"`
    Assignee    *User      `json:"assignee,omitempty"`
    CreatorID   uint       `json:"creator_id" gorm:"not null"`
    Creator     User       `json:"creator,omitempty"`
    Status      string     `json:"status" gorm:"default:'todo'"` // todo, in_progress, review, done
    Priority    string     `json:"priority" gorm:"default:'medium'"` // low, medium, high, urgent
    DueDate     *time.Time `json:"due_date,omitempty"`
    CompletedAt *time.Time `json:"completed_at,omitempty"`
    EstimatedHours float64 `json:"estimated_hours" gorm:"default:0"`
    ActualHours    float64 `json:"actual_hours" gorm:"default:0"`
    Tags        []Tag      `json:"tags,omitempty" gorm:"many2many:task_tags;"`
    Comments    []TaskComment `json:"comments,omitempty"`
    Attachments []TaskAttachment `json:"attachments,omitempty"`
    Dependencies []Task    `json:"dependencies,omitempty" gorm:"many2many:task_dependencies;joinForeignKey:task_id;joinReferences:dependency_id"`
    Position    int        `json:"position" gorm:"default:0"`
}

type TaskComment struct {
    BaseModel
    TaskID   uint   `json:"task_id" gorm:"not null"`
    UserID   uint   `json:"user_id" gorm:"not null"`
    User     User   `json:"user,omitempty"`
    Content  string `json:"content" gorm:"not null"`
    ParentID *uint  `json:"parent_id,omitempty"`
    Parent   *TaskComment `json:"parent,omitempty"`
    Replies  []TaskComment `json:"replies,omitempty" gorm:"foreignKey:ParentID"`
}

type TaskAttachment struct {
    BaseModel
    TaskID   uint   `json:"task_id" gorm:"not null"`
    UserID   uint   `json:"user_id" gorm:"not null"`
    User     User   `json:"user,omitempty"`
    FileName string `json:"file_name" gorm:"not null"`
    FileURL  string `json:"file_url" gorm:"not null"`
    FileSize int64  `json:"file_size"`
    MimeType string `json:"mime_type"`
}

type TimeEntry struct {
    BaseModel
    TaskID      uint      `json:"task_id" gorm:"not null"`
    Task        Task      `json:"task,omitempty"`
    UserID      uint      `json:"user_id" gorm:"not null"`
    User        User      `json:"user,omitempty"`
    Description string    `json:"description"`
    Hours       float64   `json:"hours" gorm:"not null"`
    Date        time.Time `json:"date" gorm:"not null"`
    Billable    bool      `json:"billable" gorm:"default:false"`
}
```

This comprehensive guide provides real-world examples of how to extend the Go-Vue framework for different types of applications. Each example shows the complete flow from models to services to handlers to frontend components.

## 🗑️ Regarding the Backend Folder

**Yes, you should remove the `backend/` folder.** Here's why:

1. **Redundant Code**: It contains an old, simple version of the server that's been superseded by the proper structure in `cmd/server/main.go`

2. **Confusion**: Having both `backend/main.go` and `cmd/server/main.go` creates confusion about which is the actual entry point

3. **Outdated Architecture**: The backend folder uses a simple, monolithic approach without the clean architecture patterns implemented in the main framework

4. **Different Dependencies**: It has its own `go.mod` which conflicts with the main module

The main application now properly follows Go project layout standards with `cmd/server/main.go` as the entry point.
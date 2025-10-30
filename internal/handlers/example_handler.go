package handlers

import (
	"strconv"

	"github.com/gin-gonic/gin"

	"go-vue-monolith/internal/middleware"
	"go-vue-monolith/internal/services"
	"go-vue-monolith/pkg/response"
)

// ExampleHandler demonstrates a generic CRUD handler pattern
// This serves as a template for implementing business-specific handlers
type ExampleHandler struct {
	exampleService *services.ExampleService
}

// NewExampleHandler creates a new example handler
func NewExampleHandler(exampleService *services.ExampleService) *ExampleHandler {
	return &ExampleHandler{
		exampleService: exampleService,
	}
}

// GetAll godoc
// @Summary Get all entities
// @Description Get a paginated list of entities
// @Tags examples
// @Accept json
// @Produce json
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.PaginatedResponse
// @Failure 500 {object} response.Response
// @Router /api/examples [get]
func (h *ExampleHandler) GetAll(c *gin.Context) {
	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	entities, total, err := h.exampleService.GetAll(page, limit)
	if err != nil {
		response.InternalError(c, "Failed to fetch entities")
		return
	}

	pagination := response.CalculatePagination(page, limit, int(total))
	response.Paginated(c, entities, pagination, "Entities retrieved successfully")
}

// GetByID godoc
// @Summary Get entity by ID
// @Description Get a single entity by its ID
// @Tags examples
// @Accept json
// @Produce json
// @Param id path int true "Entity ID"
// @Success 200 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/examples/{id} [get]
func (h *ExampleHandler) GetByID(c *gin.Context) {
	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid entity ID")
		return
	}

	entity, err := h.exampleService.GetByID(uint(id))
	if err != nil {
		if err.Error() == "entity not found" {
			response.NotFound(c, "Entity not found")
			return
		}
		response.InternalError(c, "Failed to fetch entity")
		return
	}

	response.Success(c, entity, "Entity retrieved successfully")
}

// Create godoc
// @Summary Create new entity
// @Description Create a new entity
// @Tags examples
// @Accept json
// @Produce json
// @Param entity body services.CreateRequest true "Entity data"
// @Success 201 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 500 {object} response.Response
// @Security ApiKeyAuth
// @Router /api/examples [post]
func (h *ExampleHandler) Create(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		response.Unauthorized(c, "Authentication required")
		return
	}

	var req services.CreateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format")
		return
	}

	entity, err := h.exampleService.Create(userID, &req)
	if err != nil {
		response.InternalError(c, "Failed to create entity")
		return
	}

	response.Created(c, entity, "Entity created successfully")
}

// Update godoc
// @Summary Update entity
// @Description Update an existing entity
// @Tags examples
// @Accept json
// @Produce json
// @Param id path int true "Entity ID"
// @Param entity body services.UpdateRequest true "Entity update data"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Security ApiKeyAuth
// @Router /api/examples/{id} [put]
func (h *ExampleHandler) Update(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		response.Unauthorized(c, "Authentication required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid entity ID")
		return
	}

	var req services.UpdateRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		response.BadRequest(c, "Invalid request format")
		return
	}

	entity, err := h.exampleService.Update(uint(id), userID, &req)
	if err != nil {
		if err.Error() == "entity not found" {
			response.NotFound(c, "Entity not found")
			return
		}
		if err.Error() == "unauthorized to update this entity" {
			response.Forbidden(c, "Unauthorized to update this entity")
			return
		}
		response.InternalError(c, "Failed to update entity")
		return
	}

	response.Success(c, entity, "Entity updated successfully")
}

// Delete godoc
// @Summary Delete entity
// @Description Delete an entity
// @Tags examples
// @Accept json
// @Produce json
// @Param id path int true "Entity ID"
// @Success 200 {object} response.Response
// @Failure 400 {object} response.Response
// @Failure 401 {object} response.Response
// @Failure 404 {object} response.Response
// @Failure 500 {object} response.Response
// @Security ApiKeyAuth
// @Router /api/examples/{id} [delete]
func (h *ExampleHandler) Delete(c *gin.Context) {
	userID, exists := middleware.GetCurrentUserID(c)
	if !exists {
		response.Unauthorized(c, "Authentication required")
		return
	}

	id, err := strconv.ParseUint(c.Param("id"), 10, 32)
	if err != nil {
		response.BadRequest(c, "Invalid entity ID")
		return
	}

	err = h.exampleService.Delete(uint(id), userID)
	if err != nil {
		if err.Error() == "entity not found" {
			response.NotFound(c, "Entity not found")
			return
		}
		if err.Error() == "unauthorized to delete this entity" {
			response.Forbidden(c, "Unauthorized to delete this entity")
			return
		}
		response.InternalError(c, "Failed to delete entity")
		return
	}

	response.Success(c, nil, "Entity deleted successfully")
}

// Search godoc
// @Summary Search entities
// @Description Search entities by title or description
// @Tags examples
// @Accept json
// @Produce json
// @Param q query string true "Search query"
// @Param page query int false "Page number" default(1)
// @Param limit query int false "Items per page" default(10)
// @Success 200 {object} response.PaginatedResponse
// @Failure 400 {object} response.Response
// @Failure 500 {object} response.Response
// @Router /api/examples/search [get]
func (h *ExampleHandler) Search(c *gin.Context) {
	query := c.Query("q")
	if query == "" {
		response.BadRequest(c, "Search query is required")
		return
	}

	page, _ := strconv.Atoi(c.DefaultQuery("page", "1"))
	limit, _ := strconv.Atoi(c.DefaultQuery("limit", "10"))

	if page < 1 {
		page = 1
	}
	if limit < 1 || limit > 100 {
		limit = 10
	}

	entities, total, err := h.exampleService.Search(query, page, limit)
	if err != nil {
		response.InternalError(c, "Search failed")
		return
	}

	pagination := response.CalculatePagination(page, limit, int(total))
	response.Paginated(c, entities, pagination, "Search results")
}
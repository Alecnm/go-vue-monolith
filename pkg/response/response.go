package response

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response represents the standard API response structure
type Response struct {
	Success bool        `json:"success"`
	Message string      `json:"message,omitempty"`
	Data    interface{} `json:"data,omitempty"`
	Error   string      `json:"error,omitempty"`
	Code    int         `json:"code"`
}

// PaginatedResponse represents a paginated API response
type PaginatedResponse struct {
	Response
	Pagination *PaginationMeta `json:"pagination,omitempty"`
}

// PaginationMeta contains pagination information
type PaginationMeta struct {
	CurrentPage int `json:"current_page"`
	PerPage     int `json:"per_page"`
	Total       int `json:"total"`
	TotalPages  int `json:"total_pages"`
	HasNext     bool `json:"has_next"`
	HasPrev     bool `json:"has_prev"`
}

// Success sends a successful response
func Success(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
		Code:    http.StatusOK,
	})
}

// Created sends a 201 Created response
func Created(c *gin.Context, data interface{}, message string) {
	c.JSON(http.StatusCreated, Response{
		Success: true,
		Message: message,
		Data:    data,
		Code:    http.StatusCreated,
	})
}

// BadRequest sends a 400 Bad Request response
func BadRequest(c *gin.Context, error string) {
	c.JSON(http.StatusBadRequest, Response{
		Success: false,
		Error:   error,
		Code:    http.StatusBadRequest,
	})
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(c *gin.Context, error string) {
	c.JSON(http.StatusUnauthorized, Response{
		Success: false,
		Error:   error,
		Code:    http.StatusUnauthorized,
	})
}

// Forbidden sends a 403 Forbidden response
func Forbidden(c *gin.Context, error string) {
	c.JSON(http.StatusForbidden, Response{
		Success: false,
		Error:   error,
		Code:    http.StatusForbidden,
	})
}

// NotFound sends a 404 Not Found response
func NotFound(c *gin.Context, error string) {
	c.JSON(http.StatusNotFound, Response{
		Success: false,
		Error:   error,
		Code:    http.StatusNotFound,
	})
}

// InternalError sends a 500 Internal Server Error response
func InternalError(c *gin.Context, error string) {
	c.JSON(http.StatusInternalServerError, Response{
		Success: false,
		Error:   error,
		Code:    http.StatusInternalServerError,
	})
}

// ValidationError sends a 422 Unprocessable Entity response
func ValidationError(c *gin.Context, error string) {
	c.JSON(http.StatusUnprocessableEntity, Response{
		Success: false,
		Error:   error,
		Code:    http.StatusUnprocessableEntity,
	})
}

// Paginated sends a paginated response
func Paginated(c *gin.Context, data interface{}, pagination *PaginationMeta, message string) {
	c.JSON(http.StatusOK, PaginatedResponse{
		Response: Response{
			Success: true,
			Message: message,
			Data:    data,
			Code:    http.StatusOK,
		},
		Pagination: pagination,
	})
}

// Custom sends a custom response with specified status code
func Custom(c *gin.Context, statusCode int, data interface{}, message string, error string) {
	success := statusCode >= 200 && statusCode < 300
	
	response := Response{
		Success: success,
		Data:    data,
		Code:    statusCode,
	}
	
	if success {
		response.Message = message
	} else {
		response.Error = error
	}
	
	c.JSON(statusCode, response)
}

// CalculatePagination calculates pagination metadata
func CalculatePagination(page, perPage, total int) *PaginationMeta {
	if page < 1 {
		page = 1
	}
	if perPage < 1 {
		perPage = 10
	}
	
	totalPages := (total + perPage - 1) / perPage
	hasNext := page < totalPages
	hasPrev := page > 1
	
	return &PaginationMeta{
		CurrentPage: page,
		PerPage:     perPage,
		Total:       total,
		TotalPages:  totalPages,
		HasNext:     hasNext,
		HasPrev:     hasPrev,
	}
}
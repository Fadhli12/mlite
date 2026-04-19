package util

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

// Response is the standard API response envelope.
type Response struct {
	Success bool        `json:"success"`
	Data    interface{} `json:"data,omitempty"`
	Message string      `json:"message,omitempty"`
	Code    string      `json:"code,omitempty"`
}

// PaginatedResponse wraps a paginated list result.
type PaginatedResponse struct {
	Success  bool        `json:"success"`
	Data     interface{} `json:"data"`
	Page     int         `json:"page"`
	PerPage  int         `json:"perPage"`
	Total    int         `json:"total"`
	LastPage int         `json:"lastPage"`
}

// Success writes a 200 JSON response with the given data.
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Success: true,
		Data:    data,
	})
}

// Error writes a JSON error response with the given HTTP status, message, and error code.
func Error(c *gin.Context, status int, message, code string) {
	c.JSON(status, Response{
		Success: false,
		Message: message,
		Code:    code,
	})
}

// Paginated writes a 200 JSON response with pagination metadata.
func Paginated(c *gin.Context, items interface{}, page, perPage, total int) {
	lastPage := 0
	if perPage > 0 {
		lastPage = total / perPage
		if total%perPage != 0 {
			lastPage++
		}
	}

	c.JSON(http.StatusOK, PaginatedResponse{
		Success:  true,
		Data:     items,
		Page:     page,
		PerPage:  perPage,
		Total:    total,
		LastPage: lastPage,
	})
}

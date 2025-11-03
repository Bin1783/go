// Package ginresponse provides a unified response wrapper for Gin framework.
// It offers standardized HTTP response formats and convenient response methods.
package ginresponse

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
)

// Response represents the standard JSON response structure
type Response struct {
	Code      int         `json:"code"`                // Business status code
	Message   string      `json:"message"`             // Response message
	Data      interface{} `json:"data,omitempty"`      // Response data (optional)
	Timestamp int64       `json:"timestamp,omitempty"` // Response timestamp (optional)
}

// PaginationResponse represents the paginated response structure
type PaginationResponse struct {
	List       interface{} `json:"list"`        // Data list
	Total      int64       `json:"total"`       // Total number of records
	Page       int         `json:"page"`        // Current page number
	PageSize   int         `json:"pageSize"`    // Page size
	TotalPages int         `json:"totalPages"`  // Total number of pages
}

// Business error codes
const (
	CodeSuccess           = 200  // Success
	CodeBadRequest        = 400  // Bad Request
	CodeUnauthorized      = 401  // Unauthorized
	CodeForbidden         = 403  // Forbidden
	CodeNotFound          = 404  // Not Found
	CodeInternalError     = 500  // Internal Server Error
	CodeBusinessError     = 1000 // Business logic error
	CodeValidationError   = 1001 // Validation error
	CodePermissionDenied  = 1002 // Permission denied
	CodeResourceNotFound  = 1003 // Resource not found
	CodeOperationFailed   = 1004 // Operation failed
)

// Success sends a success response with data
func Success(c *gin.Context, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      CodeSuccess,
		Message:   "success",
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

// SuccessWithMessage sends a success response with custom message and data
func SuccessWithMessage(c *gin.Context, message string, data interface{}) {
	c.JSON(http.StatusOK, Response{
		Code:      CodeSuccess,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

// Error sends an error response with custom code and message
func Error(c *gin.Context, code int, message string) {
	statusCode := getHTTPStatusCode(code)
	c.JSON(statusCode, Response{
		Code:      code,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// ErrorWithData sends an error response with custom code, message and data
func ErrorWithData(c *gin.Context, code int, message string, data interface{}) {
	statusCode := getHTTPStatusCode(code)
	c.JSON(statusCode, Response{
		Code:      code,
		Message:   message,
		Data:      data,
		Timestamp: time.Now().Unix(),
	})
}

// Fail sends a quick failure response with default error code
func Fail(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Response{
		Code:      CodeBadRequest,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// SuccessWithPagination sends a paginated success response
func SuccessWithPagination(c *gin.Context, data interface{}, total int64, page int, pageSize int) {
	totalPages := int((total + int64(pageSize) - 1) / int64(pageSize))
	if totalPages == 0 {
		totalPages = 1
	}

	paginationData := PaginationResponse{
		List:       data,
		Total:      total,
		Page:       page,
		PageSize:   pageSize,
		TotalPages: totalPages,
	}

	c.JSON(http.StatusOK, Response{
		Code:      CodeSuccess,
		Message:   "success",
		Data:      paginationData,
		Timestamp: time.Now().Unix(),
	})
}

// BadRequest sends a 400 Bad Request response
func BadRequest(c *gin.Context, message string) {
	c.JSON(http.StatusBadRequest, Response{
		Code:      CodeBadRequest,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// Unauthorized sends a 401 Unauthorized response
func Unauthorized(c *gin.Context, message string) {
	c.JSON(http.StatusUnauthorized, Response{
		Code:      CodeUnauthorized,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// Forbidden sends a 403 Forbidden response
func Forbidden(c *gin.Context, message string) {
	c.JSON(http.StatusForbidden, Response{
		Code:      CodeForbidden,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// NotFound sends a 404 Not Found response
func NotFound(c *gin.Context, message string) {
	c.JSON(http.StatusNotFound, Response{
		Code:      CodeNotFound,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// InternalServerError sends a 500 Internal Server Error response
func InternalServerError(c *gin.Context, message string) {
	c.JSON(http.StatusInternalServerError, Response{
		Code:      CodeInternalError,
		Message:   message,
		Timestamp: time.Now().Unix(),
	})
}

// getHTTPStatusCode maps business error codes to HTTP status codes
func getHTTPStatusCode(code int) int {
	switch code {
	case CodeSuccess:
		return http.StatusOK
	case CodeBadRequest, CodeValidationError:
		return http.StatusBadRequest
	case CodeUnauthorized:
		return http.StatusUnauthorized
	case CodeForbidden, CodePermissionDenied:
		return http.StatusForbidden
	case CodeNotFound, CodeResourceNotFound:
		return http.StatusNotFound
	case CodeInternalError, CodeBusinessError, CodeOperationFailed:
		return http.StatusInternalServerError
	default:
		// For unknown codes, return 500 by default
		return http.StatusInternalServerError
	}
}
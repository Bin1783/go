package ginresponse

import (
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

// ExampleSuccess demonstrates how to use Success response
func ExampleSuccess() {
    gin.SetMode(gin.TestMode)
    r := gin.Default()
    
    r.GET("/users", func(c *gin.Context) {
        users := []string{"Alice", "Bob", "Charlie"}
        Success(c, users)
    })
    
    req, _ := http.NewRequest("GET", "/users", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    
    // Response will be a JSON with code 200, message "success", and the users data
}

// ExampleSuccessWithMessage demonstrates how to use SuccessWithMessage response
func ExampleSuccessWithMessage() {
    gin.SetMode(gin.TestMode)
    r := gin.Default()
    
    r.POST("/users", func(c *gin.Context) {
        SuccessWithMessage(c, "User created successfully", map[string]interface{}{
            "id":   1,
            "name": "John Doe",
        })
    })
    
    req, _ := http.NewRequest("POST", "/users", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    
    // Response will be a JSON with code 200, custom message, and the user data
}

// ExampleError demonstrates how to use Error response
func ExampleError() {
    gin.SetMode(gin.TestMode)
    r := gin.Default()
    
    r.DELETE("/users/:id", func(c *gin.Context) {
        Error(c, CodeBusinessError, "Failed to delete user: user has active orders")
    })
    
    req, _ := http.NewRequest("DELETE", "/users/1", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    
    // Response will be a JSON with business error code and custom error message
}

// ExampleSuccessWithPagination demonstrates how to use SuccessWithPagination response
func ExampleSuccessWithPagination() {
    gin.SetMode(gin.TestMode)
    r := gin.Default()
    
    r.GET("/products", func(c *gin.Context) {
        products := []string{"Laptop", "Mouse", "Keyboard"}
        SuccessWithPagination(c, products, 100, 1, 10)
    })
    
    req, _ := http.NewRequest("GET", "/products", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    
    // Response will be a JSON with paginated data structure
}

// ExampleBadRequest demonstrates how to use BadRequest response
func ExampleBadRequest() {
    gin.SetMode(gin.TestMode)
    r := gin.Default()
    
    r.POST("/login", func(c *gin.Context) {
        BadRequest(c, "Invalid email or password")
    })
    
    req, _ := http.NewRequest("POST", "/login", nil)
    w := httptest.NewRecorder()
    r.ServeHTTP(w, req)
    
    // Response will be a JSON with 400 status code and error message
}

// TestSuccessResponse tests the Success response function
func TestSuccessResponse(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    router.GET("/test", func(c *gin.Context) {
        data := map[string]interface{}{"name": "test"}
        Success(c, data)
    })
    
    req, _ := http.NewRequest("GET", "/test", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    assert.Contains(t, w.Body.String(), `"code":200`)
    assert.Contains(t, w.Body.String(), `"message":"success"`)
    assert.Contains(t, w.Body.String(), `"data":{"name":"test"}`)
}

// TestErrorResponse tests the Error response function
func TestErrorResponse(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    router.GET("/test", func(c *gin.Context) {
        Error(c, CodeValidationError, "Validation failed")
    })
    
    req, _ := http.NewRequest("GET", "/test", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusBadRequest, w.Code)
    assert.Contains(t, w.Body.String(), `"code":1001`)
    assert.Contains(t, w.Body.String(), `"message":"Validation failed"`)
}

// TestPaginationResponse tests the SuccessWithPagination response function
func TestPaginationResponse(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    router.GET("/test", func(c *gin.Context) {
        data := []string{"item1", "item2"}
        SuccessWithPagination(c, data, 25, 1, 10)
    })
    
    req, _ := http.NewRequest("GET", "/test", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    assert.Contains(t, w.Body.String(), `"code":200`)
    assert.Contains(t, w.Body.String(), `"list":["item1","item2"]`)
    assert.Contains(t, w.Body.String(), `"total":25`)
    assert.Contains(t, w.Body.String(), `"page":1`)
    assert.Contains(t, w.Body.String(), `"pageSize":10`)
    assert.Contains(t, w.Body.String(), `"totalPages":3`)
}

// TestHTTPStatusCodes tests that business error codes map to correct HTTP status codes
func TestHTTPStatusCodes(t *testing.T) {
    tests := []struct {
        businessCode int
        expectedHTTP int
    }{
        {CodeSuccess, http.StatusOK},
        {CodeBadRequest, http.StatusBadRequest},
        {CodeUnauthorized, http.StatusUnauthorized},
        {CodeForbidden, http.StatusForbidden},
        {CodeNotFound, http.StatusNotFound},
        {CodeInternalError, http.StatusInternalServerError},
        {CodeBusinessError, http.StatusInternalServerError},
        {CodeValidationError, http.StatusBadRequest},
        {CodePermissionDenied, http.StatusForbidden},
        {CodeResourceNotFound, http.StatusNotFound},
        {CodeOperationFailed, http.StatusInternalServerError},
        {9999, http.StatusInternalServerError}, // Unknown code
    }
    
    for _, test := range tests {
        assert.Equal(t, test.expectedHTTP, getHTTPStatusCode(test.businessCode))
    }
}
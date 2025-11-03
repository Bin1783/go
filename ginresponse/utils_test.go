package ginresponse

import (
    "errors"
    "net/http"
    "net/http/httptest"
    "testing"

    "github.com/gin-gonic/gin"
    "github.com/stretchr/testify/assert"
)

func TestBusinessError(t *testing.T) {
    err := NewBusinessError(CodeValidationError, "Invalid input")
    
    assert.Equal(t, CodeValidationError, err.Code)
    assert.Equal(t, "Invalid input", err.Message)
    assert.Equal(t, "Invalid input", err.Error())
}

func TestErrorHandlerMiddleware(t *testing.T) {
    gin.SetMode(gin.TestMode)
    
    // Create error handler
    errorHandler := NewErrorHandler()
    
    // Create router with error handling middleware
    router := gin.New()
    router.Use(errorHandler.HandleError())
    
    // Add a route that panics
    router.GET("/panic", func(c *gin.Context) {
        panic("test panic")
    })
    
    // Add a route that returns business error
    router.GET("/error", func(c *gin.Context) {
        panic(NewBusinessError(CodeBusinessError, "business logic error"))
    })
    
    // Test panic recovery
    req, _ := http.NewRequest("GET", "/panic", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusInternalServerError, w.Code)
    assert.Contains(t, w.Body.String(), `"code":500`)
    
    // Test business error handling
    req2, _ := http.NewRequest("GET", "/error", nil)
    w2 := httptest.NewRecorder()
    router.ServeHTTP(w2, req2)
    
    assert.Equal(t, http.StatusInternalServerError, w2.Code)
    assert.Contains(t, w2.Body.String(), `"code":1000`)
    assert.Contains(t, w2.Body.String(), `"message":"business logic error"`)
}

func TestContextHelpers(t *testing.T) {
    gin.SetMode(gin.TestMode)
    c, _ := gin.CreateTestContext(httptest.NewRecorder())
    
    // Test user ID context
    SetUserID(c, "user123")
    userID, exists := GetUserID(c)
    assert.True(t, exists)
    assert.Equal(t, "user123", userID)
    
    // Test request ID context
    SetRequestID(c, "req456")
    requestID, exists := GetRequestID(c)
    assert.True(t, exists)
    assert.Equal(t, "req456", requestID)
}

func TestValidateRequest(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    // Test successful validation
    router.GET("/valid", func(c *gin.Context) {
        if !ValidateRequest(c, func(c *gin.Context) error {
            return nil
        }) {
            return
        }
        Success(c, "valid")
    })
    
    req, _ := http.NewRequest("GET", "/valid", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    
    // Test failed validation
    router.GET("/invalid", func(c *gin.Context) {
        if !ValidateRequest(c, func(c *gin.Context) error {
            return errors.New("validation failed")
        }) {
            return
        }
        Success(c, "should not reach here")
    })
    
    req2, _ := http.NewRequest("GET", "/invalid", nil)
    w2 := httptest.NewRecorder()
    router.ServeHTTP(w2, req2)
    
    assert.Equal(t, http.StatusBadRequest, w2.Code)
    assert.Contains(t, w2.Body.String(), `"code":1001`)
}

func TestSuccessWithDataHeader(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    headers := map[string]string{
        "X-Custom-Header": "custom-value",
        "X-Request-ID":    "req123",
    }
    
    router.GET("/test", func(c *gin.Context) {
        SuccessWithDataHeader(c, map[string]string{"key": "value"}, headers)
    })
    
    req, _ := http.NewRequest("GET", "/test", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusOK, w.Code)
    assert.Equal(t, "custom-value", w.Header().Get("X-Custom-Header"))
    assert.Equal(t, "req123", w.Header().Get("X-Request-ID"))
}

func TestErrorWithDataHeader(t *testing.T) {
    gin.SetMode(gin.TestMode)
    router := gin.New()
    
    headers := map[string]string{
        "X-Error-Code": "VALIDATION_ERROR",
    }
    
    router.GET("/test", func(c *gin.Context) {
        ErrorWithDataHeader(c, CodeValidationError, "invalid input", nil, headers)
    })
    
    req, _ := http.NewRequest("GET", "/test", nil)
    w := httptest.NewRecorder()
    router.ServeHTTP(w, req)
    
    assert.Equal(t, http.StatusBadRequest, w.Code)
    assert.Equal(t, "VALIDATION_ERROR", w.Header().Get("X-Error-Code"))
}

func TestAsyncResponse(t *testing.T) {
    gin.SetMode(gin.TestMode)
    c, _ := gin.CreateTestContext(httptest.NewRecorder())
    
    AsyncResponse(c, "task123")
    
    assert.Equal(t, http.StatusAccepted, c.Writer.Status())
}

func TestNoContent(t *testing.T) {
    gin.SetMode(gin.TestMode)
    c, _ := gin.CreateTestContext(httptest.NewRecorder())
    
    NoContent(c)
    
    assert.Equal(t, http.StatusNoContent, c.Writer.Status())
}

func TestCreated(t *testing.T) {
    gin.SetMode(gin.TestMode)
    c, _ := gin.CreateTestContext(httptest.NewRecorder())
    
    data := map[string]interface{}{"id": 1, "name": "test"}
    Created(c, data)
    
    assert.Equal(t, http.StatusCreated, c.Writer.Status())
}

func TestAccepted(t *testing.T) {
    gin.SetMode(gin.TestMode)
    c, _ := gin.CreateTestContext(httptest.NewRecorder())
    
    data := map[string]interface{}{"task_id": "task123"}
    Accepted(c, data)
    
    assert.Equal(t, http.StatusAccepted, c.Writer.Status())
}

func TestGetCurrentTimestamp(t *testing.T) {
    timestamp := getCurrentTimestamp()
    assert.Greater(t, timestamp, int64(1600000000)) // Should be greater than 2020 timestamp
}
package ginresponse

import (
    "net/http"
    "time"

    "github.com/gin-gonic/gin"
)

// ErrorHandler is a middleware for handling errors in a standardized way
type ErrorHandler struct {
    // Logger function for error logging, optional
    Logger func(err error, c *gin.Context)
}

// NewErrorHandler creates a new error handler middleware
func NewErrorHandler() *ErrorHandler {
    return &ErrorHandler{
        Logger: func(err error, c *gin.Context) {
            // Default logger - can be customized
            gin.DefaultErrorWriter.Write([]byte(err.Error()))
        },
    }
}

// HandleError middleware recovers from panics and returns standardized error responses
func (eh *ErrorHandler) HandleError() gin.HandlerFunc {
    return gin.CustomRecovery(func(c *gin.Context, recovered interface{}) {
        var err error
        switch x := recovered.(type) {
        case string:
            err = &BusinessError{Code: CodeInternalError, Message: x}
        case error:
            err = x
        default:
            err = &BusinessError{Code: CodeInternalError, Message: "Unknown error"}
        }

        // Log the error
        if eh.Logger != nil {
            eh.Logger(err, c)
        }

        // Return standardized error response
        if businessErr, ok := err.(*BusinessError); ok {
            Error(c, businessErr.Code, businessErr.Message)
        } else {
            InternalServerError(c, err.Error())
        }

        c.Abort()
    })
}

// BusinessError represents a business logic error
type BusinessError struct {
    Code    int    `json:"code"`
    Message string `json:"message"`
}

func (e *BusinessError) Error() string {
    return e.Message
}

// NewBusinessError creates a new business error
func NewBusinessError(code int, message string) *BusinessError {
    return &BusinessError{
        Code:    code,
        Message: message,
    }
}

// ContextKey is used for context values
type ContextKey string

const (
    // UserIDKey is the context key for user ID
    UserIDKey ContextKey = "user_id"
    // RequestIDKey is the context key for request ID
    RequestIDKey ContextKey = "request_id"
)

// GetUserID retrieves user ID from context
func GetUserID(c *gin.Context) (interface{}, bool) {
    userID, exists := c.Get(string(UserIDKey))
    return userID, exists
}

// SetUserID sets user ID in context
func SetUserID(c *gin.Context, userID interface{}) {
    c.Set(string(UserIDKey), userID)
}

// GetRequestID retrieves request ID from context
func GetRequestID(c *gin.Context) (string, bool) {
    requestID, exists := c.Get(string(RequestIDKey))
    if !exists {
        return "", false
    }
    
    if id, ok := requestID.(string); ok {
        return id, true
    }
    
    return "", false
}

// SetRequestID sets request ID in context
func SetRequestID(c *gin.Context, requestID string) {
    c.Set(string(RequestIDKey), requestID)
}

// ValidateRequest validates the request and returns error if validation fails
func ValidateRequest(c *gin.Context, validator func(*gin.Context) error) bool {
    if err := validator(c); err != nil {
        Error(c, CodeValidationError, err.Error())
        c.Abort()
        return false
    }
    return true
}

// SuccessWithDataHeader sends success response with custom headers
func SuccessWithDataHeader(c *gin.Context, data interface{}, headers map[string]string) {
    // Set custom headers
    for key, value := range headers {
        c.Header(key, value)
    }
    Success(c, data)
}

// ErrorWithDataHeader sends error response with custom headers
func ErrorWithDataHeader(c *gin.Context, code int, message string, data interface{}, headers map[string]string) {
    // Set custom headers
    for key, value := range headers {
        c.Header(key, value)
    }
    ErrorWithData(c, code, message, data)
}

// AsyncResponse handles asynchronous response patterns
func AsyncResponse(c *gin.Context, taskID string) {
    c.JSON(http.StatusAccepted, Response{
        Code:      CodeSuccess,
        Message:   "Task accepted and processing",
        Data:      map[string]string{"task_id": taskID},
        Timestamp: getCurrentTimestamp(),
    })
}

// NoContent sends a 204 No Content response
func NoContent(c *gin.Context) {
    c.Status(http.StatusNoContent)
}

// Created sends a 201 Created response
func Created(c *gin.Context, data interface{}) {
    c.JSON(http.StatusCreated, Response{
        Code:      CodeSuccess,
        Message:   "Resource created successfully",
        Data:      data,
        Timestamp: getCurrentTimestamp(),
    })
}

// Accepted sends a 202 Accepted response
func Accepted(c *gin.Context, data interface{}) {
    c.JSON(http.StatusAccepted, Response{
        Code:      CodeSuccess,
        Message:   "Request accepted for processing",
        Data:      data,
        Timestamp: getCurrentTimestamp(),
    })
}

// getCurrentTimestamp returns the current Unix timestamp
func getCurrentTimestamp() int64 {
    return time.Now().Unix()
}
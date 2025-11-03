# Gin Response Package

一个为 Gin 框架设计的统一响应包，提供标准化的 HTTP 响应格式和便捷的响应方法。

## 功能特性

- ✅ 统一的 JSON 响应格式
- ✅ 便捷的响应方法
- ✅ 分页响应支持
- ✅ 常见 HTTP 状态码封装
- ✅ 业务错误码管理
- ✅ 自动时间戳添加
- ✅ 完整的测试覆盖

## 安装

```bash
go get github.com/your-username/ginresponse
```

## 快速开始

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/your-username/ginresponse"
)

func main() {
    r := gin.Default()
    
    // 成功响应示例
    r.GET("/users", func(c *gin.Context) {
        users := []string{"Alice", "Bob", "Charlie"}
        ginresponse.Success(c, users)
    })
    
    // 错误响应示例
    r.GET("/error", func(c *gin.Context) {
        ginresponse.BadRequest(c, "Invalid parameters")
    })
    
    r.Run(":8080")
}
```

## API 文档

### 响应结构

#### 标准响应格式

```json
{
    "code": 200,
    "message": "success",
    "data": {},
    "timestamp": 1234567890
}
```

#### 分页响应格式

```json
{
    "code": 200,
    "message": "success",
    "data": {
        "list": [],
        "total": 100,
        "page": 1,
        "pageSize": 10,
        "totalPages": 10
    },
    "timestamp": 1234567890
}
```

### 核心方法

#### Success(c *gin.Context, data interface{})
发送成功响应，默认 200 状态码。

```go
ginresponse.Success(c, map[string]interface{}{
    "id":   1,
    "name": "John Doe",
})
```

#### SuccessWithMessage(c *gin.Context, message string, data interface{})
发送带自定义消息的成功响应。

```go
ginresponse.SuccessWithMessage(c, "User created successfully", user)
```

#### Error(c *gin.Context, code int, message string)
发送错误响应，根据业务错误码自动映射 HTTP 状态码。

```go
ginresponse.Error(c, ginresponse.CodeBusinessError, "Operation failed")
```

#### ErrorWithData(c *gin.Context, code int, message string, data interface{})
发送带数据的错误响应。

```go
ginresponse.ErrorWithData(c, ginresponse.CodeValidationError, "Validation failed", errors)
```

#### Fail(c *gin.Context, message string)
快速失败响应，默认 400 状态码。

```go
ginresponse.Fail(c, "Invalid request parameters")
```

#### SuccessWithPagination(c *gin.Context, data interface{}, total int64, page int, pageSize int)
发送分页响应。

```go
ginresponse.SuccessWithPagination(c, users, 100, 1, 10)
```

### HTTP 状态码方法

#### BadRequest(c *gin.Context, message string)
400 Bad Request 错误响应。

```go
ginresponse.BadRequest(c, "Invalid email format")
```

#### Unauthorized(c *gin.Context, message string)
401 Unauthorized 错误响应。

```go
ginresponse.Unauthorized(c, "Authentication required")
```

#### Forbidden(c *gin.Context, message string)
403 Forbidden 错误响应。

```go
ginresponse.Forbidden(c, "Access denied")
```

#### NotFound(c *gin.Context, message string)
404 Not Found 错误响应。

```go
ginresponse.NotFound(c, "User not found")
```

#### InternalServerError(c *gin.Context, message string)
500 Internal Server Error 错误响应。

```go
ginresponse.InternalServerError(c, "Database connection failed")
```

## 错误码定义

| 错误码 | 名称 | 描述 |
|--------|------|------|
| 200 | CodeSuccess | 成功 |
| 400 | CodeBadRequest | 错误请求 |
| 401 | CodeUnauthorized | 未授权 |
| 403 | CodeForbidden | 禁止访问 |
| 404 | CodeNotFound | 资源未找到 |
| 500 | CodeInternalError | 内部服务器错误 |
| 1000 | CodeBusinessError | 业务逻辑错误 |
| 1001 | CodeValidationError | 验证错误 |
| 1002 | CodePermissionDenied | 权限被拒绝 |
| 1003 | CodeResourceNotFound | 资源未找到 |
| 1004 | CodeOperationFailed | 操作失败 |

## 完整示例

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/your-username/ginresponse"
)

type User struct {
    ID   int    `json:"id"`
    Name string `json:"name"`
    Age  int    `json:"age"`
}

func main() {
    r := gin.Default()
    
    // 获取用户列表（分页）
    r.GET("/users", func(c *gin.Context) {
        // 模拟数据
        users := []User{
            {ID: 1, Name: "Alice", Age: 25},
            {ID: 2, Name: "Bob", Age: 30},
            {ID: 3, Name: "Charlie", Age: 35},
        }
        
        ginresponse.SuccessWithPagination(c, users, 100, 1, 10)
    })
    
    // 创建用户
    r.POST("/users", func(c *gin.Context) {
        var user User
        if err := c.ShouldBindJSON(&user); err != nil {
            ginresponse.BadRequest(c, "Invalid user data")
            return
        }
        
        // 模拟创建用户
        user.ID = 4
        
        ginresponse.SuccessWithMessage(c, "User created successfully", user)
    })
    
    // 获取用户详情
    r.GET("/users/:id", func(c *gin.Context) {
        id := c.Param("id")
        
        // 模拟查找用户
        if id == "1" {
            user := User{ID: 1, Name: "Alice", Age: 25}
            ginresponse.Success(c, user)
        } else {
            ginresponse.NotFound(c, "User not found")
        }
    })
    
    // 更新用户
    r.PUT("/users/:id", func(c *gin.Context) {
        id := c.Param("id")
        
        if id != "1" {
            ginresponse.NotFound(c, "User not found")
            return
        }
        
        var user User
        if err := c.ShouldBindJSON(&user); err != nil {
            ginresponse.ValidationError(c, "Invalid user data")
            return
        }
        
        user.ID = 1
        ginresponse.SuccessWithMessage(c, "User updated successfully", user)
    })
    
    // 删除用户
    r.DELETE("/users/:id", func(c *gin.Context) {
        id := c.Param("id")
        
        if id != "1" {
            ginresponse.NotFound(c, "User not found")
            return
        }
        
        ginresponse.SuccessWithMessage(c, "User deleted successfully", nil)
    })
    
    // 处理业务错误
    r.POST("/transfer", func(c *gin.Context) {
        // 模拟业务逻辑错误
        ginresponse.Error(c, ginresponse.CodeBusinessError, "Insufficient balance")
    })
    
    r.Run(":8080")
}
```

## 响应示例

### 成功响应
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "id": 1,
        "name": "Alice",
        "age": 25
    },
    "timestamp": 1634567890
}
```

### 分页响应
```json
{
    "code": 200,
    "message": "success",
    "data": {
        "list": [
            {"id": 1, "name": "Alice", "age": 25},
            {"id": 2, "name": "Bob", "age": 30}
        ],
        "total": 100,
        "page": 1,
        "pageSize": 10,
        "totalPages": 10
    },
    "timestamp": 1634567890
}
```

### 错误响应
```json
{
    "code": 400,
    "message": "Invalid user data",
    "timestamp": 1634567890
}
```

## 测试

运行测试：

```bash
go test -v
```

运行测试覆盖率：

```bash
go test -cover
```

## 高级功能

### 错误处理中间件

提供统一的错误处理中间件，自动捕获 panic 并返回标准化的错误响应：

```go
errorHandler := ginresponse.NewErrorHandler()
router.Use(errorHandler.HandleError())

// 在处理函数中触发 panic
router.GET("/error", func(c *gin.Context) {
    panic(ginresponse.NewBusinessError(ginresponse.CodeBusinessError, "业务逻辑错误"))
})
```

### 业务错误类型

```go
// 创建业务错误
err := ginresponse.NewBusinessError(ginresponse.CodeValidationError, "输入验证失败")

// 在处理函数中使用
if err != nil {
    panic(err) // 会被错误处理中间件捕获
}
```

### Context 辅助函数

```go
// 设置和获取用户 ID
ginresponse.SetUserID(c, "user123")
userID, exists := ginresponse.GetUserID(c)

// 设置和获取请求 ID
ginresponse.SetRequestID(c, "req456")
requestID, exists := ginresponse.GetRequestID(c)
```

### 请求验证

```go
router.POST("/users", func(c *gin.Context) {
    if !ginresponse.ValidateRequest(c, func(c *gin.Context) error {
        var user User
        if err := c.ShouldBindJSON(&user); err != nil {
            return errors.New("无效的用户数据")
        }
        return nil
    }) {
        return // 验证失败，已自动返回错误响应
    }
    
    // 验证成功，继续处理
    ginresponse.Success(c, "用户创建成功")
})
```

### 带自定义头部的响应

```go
headers := map[string]string{
    "X-Custom-Header": "custom-value",
    "X-Request-ID":    "req123",
}

ginresponse.SuccessWithDataHeader(c, data, headers)
ginresponse.ErrorWithDataHeader(c, code, message, data, headers)
```

### 异步响应

```go
// 接受异步任务
ginresponse.AsyncResponse(c, "task123")
// 返回: {"code":200,"message":"Task accepted and processing","data":{"task_id":"task123"}}
```

### 其他 HTTP 状态码响应

```go
// 201 Created
ginresponse.Created(c, resource)

// 202 Accepted  
ginresponse.Accepted(c, taskInfo)

// 204 No Content
ginresponse.NoContent(c)
```

## 许可证

MIT License
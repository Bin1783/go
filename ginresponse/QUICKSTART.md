# Gin Response 快速使用指南

这个指南将帮助你快速上手使用 Gin Response 包。

## 目录结构

```
ginresponse/
├── response.go       # 核心响应函数
├── utils.go          # 工具函数和中间件
├── example_test.go   # 示例和测试
├── utils_test.go     # 工具函数测试
├── go.mod           # Go 模块文件
├── go.sum           # 依赖锁定文件
├── README.md        # 详细文档
└── example/         # 示例程序
    └── main.go      # 完整的使用示例
```

## 核心功能概览

### 1. 基础响应函数
- `Success()` - 成功响应
- `Error()` - 错误响应
- `SuccessWithPagination()` - 分页响应
- `BadRequest()`, `Unauthorized()`, `Forbidden()` 等 - HTTP 状态码响应

### 2. 高级功能
- 错误处理中间件
- 业务错误类型
- Context 辅助函数
- 请求验证
- 自定义头部响应
- 异步响应

### 3. 错误码系统
预定义了常用的业务错误码，支持自定义错误码。

## 快速开始

### 1. 安装依赖
```bash
go mod tidy
```

### 2. 基本使用
```go
package main

import (
    "github.com/gin-gonic/gin"
    "ginresponse"
)

func main() {
    r := gin.Default()
    
    r.GET("/hello", func(c *gin.Context) {
        ginresponse.Success(c, "Hello, World!")
    })
    
    r.Run(":8080")
}
```

### 3. 运行示例程序
```bash
cd example
go run main.go
```

## 常见使用场景

### 场景 1: RESTful API
```go
// GET /users - 获取用户列表
r.GET("/users", func(c *gin.Context) {
    users := []User{...}
    ginresponse.SuccessWithPagination(c, users, total, page, pageSize)
})

// POST /users - 创建用户
r.POST("/users", func(c *gin.Context) {
    var user User
    if err := c.ShouldBindJSON(&user); err != nil {
        ginresponse.BadRequest(c, "无效的用户数据")
        return
    }
    ginresponse.Created(c, user)
})
```

### 场景 2: 错误处理
```go
// 添加错误处理中间件
errorHandler := ginresponse.NewErrorHandler()
r.Use(errorHandler.HandleError())

// 在处理函数中使用业务错误
r.POST("/transfer", func(c *gin.Context) {
    if balance < amount {
        panic(ginresponse.NewBusinessError(
            ginresponse.CodeBusinessError, 
            "余额不足",
        ))
    }
    // 处理转账逻辑
})
```

### 场景 3: 请求验证
```go
r.POST("/validate", func(c *gin.Context) {
    if !ginresponse.ValidateRequest(c, func(c *gin.Context) error {
        var req RequestStruct
        if err := c.ShouldBindJSON(&req); err != nil {
            return errors.New("请求参数错误")
        }
        return nil
    }) {
        return
    }
    
    // 验证通过，继续处理
    ginresponse.Success(c, "验证成功")
})
```

## 测试

运行所有测试：
```bash
go test -v
```

查看测试覆盖率：
```bash
go test -cover
```

运行示例程序：
```bash
cd example
go run main.go
```

## API 测试

使用 curl 测试各种响应：

```bash
# 成功响应
curl http://localhost:8080/users

# 错误响应
curl http://localhost:8080/users/999

# 带自定义头部的响应
curl -v http://localhost:8080/custom-headers

# 异步任务
curl -X POST http://localhost:8080/async-task
```

## 最佳实践

1. **统一错误处理**: 使用错误处理中间件统一处理 panic 和业务错误
2. **错误码规范**: 使用预定义的错误码，保持一致性
3. **请求验证**: 使用 `ValidateRequest` 函数进行统一的请求验证
4. **分页响应**: 使用 `SuccessWithPagination` 处理列表数据
5. **Context 传递**: 使用 Context 辅助函数传递请求级别的数据

## 扩展

你可以根据需要扩展这个包：

1. **添加自定义错误码**: 在 `response.go` 中添加新的错误码常量
2. **自定义错误处理**: 创建自定义的 ErrorHandler
3. **添加响应格式**: 实现其他响应格式（如 XML、Protocol Buffers）
4. **集成日志**: 在 ErrorHandler 中集成日志系统

## 支持

如有问题或建议，请查看 README.md 文档或创建 issue。
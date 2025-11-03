package main

import (
    "errors"
    "time"

    "github.com/gin-gonic/gin"
    "ginresponse"
)

type User struct {
    ID    int    `json:"id"`
    Name  string `json:"name"`
    Email string `json:"email"`
}

func main() {
    // 设置 Gin 模式
    gin.SetMode(gin.ReleaseMode)
    
    // 创建 Gin 路由器
    r := gin.Default()
    
    // 添加错误处理中间件
    errorHandler := ginresponse.NewErrorHandler()
    r.Use(errorHandler.HandleError())
    
    // 添加中间件
    r.Use(gin.Logger())
    r.Use(gin.Recovery())
    
    // 获取用户列表（分页）
    r.GET("/users", func(c *gin.Context) {
        // 模拟数据库查询
        users := []User{
            {ID: 1, Name: "张三", Email: "zhangsan@example.com"},
            {ID: 2, Name: "李四", Email: "lisi@example.com"},
            {ID: 3, Name: "王五", Email: "wangwu@example.com"},
        }
        
        // 返回分页响应
        ginresponse.SuccessWithPagination(c, users, 100, 1, 10)
    })
    
    // 获取用户详情
    r.GET("/users/:id", func(c *gin.Context) {
        id := c.Param("id")
        
        // 模拟查找用户
        if id == "1" {
            user := User{ID: 1, Name: "张三", Email: "zhangsan@example.com"}
            ginresponse.Success(c, user)
        } else {
            ginresponse.NotFound(c, "用户不存在")
        }
    })
    
    // 创建用户
    r.POST("/users", func(c *gin.Context) {
        var user User
        if err := c.ShouldBindJSON(&user); err != nil {
            ginresponse.BadRequest(c, "请求参数错误")
            return
        }
        
        // 模拟创建用户
        user.ID = 4
        
        ginresponse.SuccessWithMessage(c, "用户创建成功", user)
    })
    
    // 更新用户
    r.PUT("/users/:id", func(c *gin.Context) {
        id := c.Param("id")
        
        if id != "1" {
            ginresponse.NotFound(c, "用户不存在")
            return
        }
        
        var user User
        if err := c.ShouldBindJSON(&user); err != nil {
            ginresponse.BadRequest(c, "请求参数错误")
            return
        }
        
        user.ID = 1
        ginresponse.SuccessWithMessage(c, "用户更新成功", user)
    })
    
    // 删除用户
    r.DELETE("/users/:id", func(c *gin.Context) {
        id := c.Param("id")
        
        if id != "1" {
            ginresponse.NotFound(c, "用户不存在")
            return
        }
        
        ginresponse.SuccessWithMessage(c, "用户删除成功", nil)
    })
    
    // 登录示例
    r.POST("/login", func(c *gin.Context) {
        var req struct {
            Username string `json:"username" binding:"required"`
            Password string `json:"password" binding:"required"`
        }
        
        if err := c.ShouldBindJSON(&req); err != nil {
            ginresponse.BadRequest(c, "用户名和密码不能为空")
            return
        }
        
        // 模拟登录验证
        if req.Username == "admin" && req.Password == "123456" {
            token := "eyJhbGciOiJIUzI1NiIsInR5cCI6IkpXVCJ9..."
            ginresponse.SuccessWithMessage(c, "登录成功", map[string]string{
                "token": token,
            })
        } else {
            ginresponse.Unauthorized(c, "用户名或密码错误")
        }
    })
    
    // 业务错误示例
    r.POST("/transfer", func(c *gin.Context) {
        var req struct {
            FromAccount string  `json:"fromAccount" binding:"required"`
            ToAccount   string  `json:"toAccount" binding:"required"`
            Amount      float64 `json:"amount" binding:"required"`
        }
        
        if err := c.ShouldBindJSON(&req); err != nil {
            ginresponse.BadRequest(c, "请求参数错误")
            return
        }
        
        // 模拟业务逻辑检查
        if req.Amount <= 0 {
            ginresponse.Error(c, ginresponse.CodeValidationError, "转账金额必须大于0")
            return
        }
        
        if req.Amount > 10000 {
            ginresponse.Error(c, ginresponse.CodeBusinessError, "余额不足")
            return
        }
        
        ginresponse.SuccessWithMessage(c, "转账成功", nil)
    })
    
    // 权限验证示例
    r.GET("/admin/users", func(c *gin.Context) {
        // 模拟权限检查
        token := c.GetHeader("Authorization")
        if token == "" {
            ginresponse.Unauthorized(c, "请先登录")
            return
        }
        
        if token != "Bearer admin-token" {
            ginresponse.Forbidden(c, "权限不足")
            return
        }
        
        // 返回管理员数据
        users := []User{
            {ID: 1, Name: "管理员", Email: "admin@example.com"},
        }
        ginresponse.Success(c, users)
    })
    
    // 服务器错误示例
    r.GET("/error", func(c *gin.Context) {
        // 模拟服务器内部错误
        ginresponse.InternalServerError(c, "数据库连接失败")
    })
    
    // 演示错误处理中间件（panic 恢复）
    r.GET("/panic", func(c *gin.Context) {
        // 这个 panic 会被错误处理中间件捕获
        panic(ginresponse.NewBusinessError(ginresponse.CodeBusinessError, "这是一个业务逻辑错误"))
    })
    
    // 演示 Context 辅助函数
    r.GET("/context-demo", func(c *gin.Context) {
        // 设置用户 ID 和请求 ID
        ginresponse.SetUserID(c, "user123")
        ginresponse.SetRequestID(c, "req456")
        
        // 获取设置的值
        userID, _ := ginresponse.GetUserID(c)
        requestID, _ := ginresponse.GetRequestID(c)
        
        ginresponse.Success(c, map[string]interface{}{
            "user_id":     userID,
            "request_id":  requestID,
        })
    })
    
    // 演示请求验证
    r.POST("/validate", func(c *gin.Context) {
        if !ginresponse.ValidateRequest(c, func(c *gin.Context) error {
            var req struct {
                Name  string `json:"name" binding:"required"`
                Email string `json:"email" binding:"required,email"`
            }
            if err := c.ShouldBindJSON(&req); err != nil {
                return errors.New("姓名和邮箱是必填字段，且邮箱格式必须正确")
            }
            return nil
        }) {
            return
        }
        
        ginresponse.SuccessWithMessage(c, "验证通过", nil)
    })
    
    // 演示带自定义头部的响应
    r.GET("/custom-headers", func(c *gin.Context) {
        headers := map[string]string{
            "X-Custom-Header": "custom-value",
            "X-Request-ID":    "req789",
            "X-API-Version":   "v1.0",
        }
        
        ginresponse.SuccessWithDataHeader(c, map[string]string{"message": "带自定义头部的响应"}, headers)
    })
    
    // 演示异步任务响应
    r.POST("/async-task", func(c *gin.Context) {
        // 模拟创建异步任务
        taskID := "task_" + time.Now().Format("20060102150405")
        ginresponse.AsyncResponse(c, taskID)
    })
    
    // 演示其他 HTTP 状态码
    r.POST("/created", func(c *gin.Context) {
        user := User{ID: 5, Name: "新用户", Email: "new@example.com"}
        ginresponse.Created(c, user)
    })
    
    r.POST("/accepted", func(c *gin.Context) {
        taskInfo := map[string]interface{}{
            "task_id": "task123",
            "status":   "pending",
        }
        ginresponse.Accepted(c, taskInfo)
    })
    
    r.DELETE("/no-content", func(c *gin.Context) {
        // 模拟删除操作，不返回内容
        ginresponse.NoContent(c)
    })
    
    // 启动服务器
    r.Run(":8080")
}
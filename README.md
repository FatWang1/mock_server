# Mock Server

一个轻量级且高度可配置的 Go Mock Server，提供灵活的 HTTP 请求匹配和响应生成功能。

## 项目目标

本项目旨在构建一个可以被轻易集成到 Go 应用程序中的模块，允许开发者根据预定义的规则，对不同的 HTTP 请求（包括请求方法、路径、查询参数、请求体等）返回定制化的响应（包括状态码、响应头和响应体）。

这个 Mock Server 将极大地简化测试、前端开发和第三方服务依赖的解耦，提供稳定且可预测的测试环境。

## 核心功能与特性

### 灵活的规则定义
- 能够定义多条匹配规则，每条规则对应一个预期的 HTTP 请求和相应的 Mock 响应
- 支持规则优先级排序，更具体的规则优先匹配

### 多维度请求匹配
- **请求方法**: 支持 GET, POST, PUT, DELETE, PATCH, HEAD, OPTIONS
- **请求路径**: 精确匹配、前缀匹配（`/api/*`）、路径参数匹配（`/users/:id`）
- **查询参数**: 根据特定的查询参数键值对进行匹配
- **请求头**: 根据特定的请求头键值对进行匹配
- **请求体**: 对 JSON 请求体中的特定字段进行匹配

### 定制化响应
- **HTTP 状态码**: 返回任意合法的 HTTP 状态码（如 200, 201, 400, 404, 500 等）
- **响应头**: 添加自定义响应头
- **响应体**: 支持 JSON、纯文本等格式的响应体
- **延迟响应**: 可配置响应延迟，模拟网络延迟

### Go 模块化封装
- 提供简洁的 Go API，可以被方便地引入到现有的 Go 项目中
- 支持作为 Gin 框架的中间件使用
- 支持独立启动为 HTTP 服务

### 动态配置加载
- 支持从 JSON 文件加载 Mock 规则
- 支持配置文件热重载（可选）
- 支持程序化添加规则

## 快速开始

### 安装

```bash
go get github.com/mock-server
```

### 基本使用

```go
package main

import (
    "log"
    "github.com/mock-server/internal/mockserver"
)

func main() {
    // 创建 Mock Server 实例
    ms := mockserver.New()

    // 从配置文件加载规则
    err := ms.AddRulesFromConfigPath("./config/mocks.json")
    if err != nil {
        log.Fatalf("无法加载 Mock 规则: %v", err)
    }

    // 添加程序化规则
    ms.AddRule(&mockserver.Rule{
        Method:      "GET",
        Path:        "/health",
        StatusCode:  200,
        ResponseBody: map[string]interface{}{
            "status": "healthy",
        },
    })

    // 启动服务器
    log.Println("Mock Server 正在监听 :8080...")
    log.Fatal(ms.Start(":8080"))
}
```

### 作为 Gin 中间件使用

```go
package main

import (
    "github.com/gin-gonic/gin"
    "github.com/mock-server/internal/mockserver"
)

func main() {
    r := gin.Default()
    
    // 创建 Mock Server
    ms := mockserver.New()
    ms.AddRulesFromConfigPath("./config/mocks.json")
    
    // 使用 Mock Server 作为中间件
    r.Use(ms.GinHandler())
    
    // 其他路由
    r.GET("/real-api", func(c *gin.Context) {
        c.JSON(200, gin.H{"message": "Real API"})
    })
    
    r.Run(":8080")
}
```

## 配置文件格式

Mock Server 使用 JSON 格式的配置文件定义规则。每个规则包含匹配条件和响应配置：

```json
[
  {
    "method": "GET",
    "path": "/users/1",
    "status_code": 200,
    "response_headers": {
      "Content-Type": "application/json",
      "X-Mock-Source": "users-get"
    },
    "response_body": {
      "id": 1,
      "name": "John Doe",
      "email": "john.doe@example.com"
    }
  },
  {
    "method": "POST",
    "path": "/users",
    "body_pattern": {
      "name": "Jane Doe"
    },
    "status_code": 201,
    "response_headers": {
      "Content-Type": "application/json"
    },
    "response_body": {
      "message": "User Jane Doe created successfully",
      "userId": 2
    },
    "delay": "1s"
  },
  {
    "method": "GET",
    "path": "/api/status",
    "query_params": {
      "env": "dev"
    },
    "status_code": 500,
    "response_headers": {
      "Content-Type": "text/plain"
    },
    "response_body": "Internal Server Error - Dev Environment"
  }
]
```

### 规则字段说明

| 字段 | 类型 | 必需 | 说明 |
|------|------|------|------|
| `method` | string | 是 | HTTP 方法 (GET, POST, PUT, DELETE, PATCH, HEAD, OPTIONS) |
| `path` | string | 是 | URL 路径，支持精确匹配、前缀匹配（`/api/*`）、路径参数（`/users/:id`） |
| `query_params` | object | 否 | 查询参数匹配，键值对形式 |
| `headers` | object | 否 | 请求头匹配，键值对形式 |
| `body_pattern` | object | 否 | 请求体 JSON 字段匹配 |
| `status_code` | integer | 否 | 响应状态码，默认为 200 |
| `response_headers` | object | 否 | 自定义响应头 |
| `response_body` | any | 否 | 响应体，支持 JSON 对象、字符串等 |
| `delay` | string | 否 | 响应延迟，如 "1s", "500ms" |

## API 参考

### MockServer

#### 构造函数
```go
func New() *MockServer
```

#### 方法

##### AddRule
```go
func (ms *MockServer) AddRule(rule *Rule) *MockServer
```
添加单个 Mock 规则。

##### AddRules
```go
func (ms *MockServer) AddRules(rules []*Rule) *MockServer
```
添加多个 Mock 规则。

##### AddRulesFromConfigPath
```go
func (ms *MockServer) AddRulesFromConfigPath(configPath string) error
```
从文件路径加载并添加规则。

##### AddRulesFromJSON
```go
func (ms *MockServer) AddRulesFromJSON(jsonData string) error
```
从 JSON 字符串加载并添加规则。

##### Handler
```go
func (ms *MockServer) Handler() http.HandlerFunc
```
返回一个 http.HandlerFunc，用于集成到标准 HTTP 服务器。

##### GinHandler
```go
func (ms *MockServer) GinHandler() func(c *gin.Context)
```
返回 Gin 中间件函数。

##### Start
```go
func (ms *MockServer) Start(addr string) error
```
启动独立的 Mock Server 监听服务。

##### StartWithContext
```go
func (ms *MockServer) StartWithContext(ctx context.Context, addr string) error
```
启动服务并支持优雅关闭。

##### Stop
```go
func (ms *MockServer) Stop() error
```
停止 Mock Server。

##### WatchConfig
```go
func (ms *MockServer) WatchConfig(configPath string)
```
监听配置文件变化并自动重载。

### Rule

#### 结构体字段
```go
type Rule struct {
    Method           string                 `json:"method"`
    Path             string                 `json:"path"`
    QueryParams      map[string]string      `json:"query_params"`
    Headers          map[string]string      `json:"headers"`
    BodyPattern      map[string]interface{} `json:"body_pattern"`
    StatusCode       int                    `json:"status_code"`
    ResponseHeaders  map[string]string      `json:"response_headers"`
    ResponseBody     interface{}            `json:"response_body"`
    Delay            time.Duration          `json:"delay"`
}
```

## 测试

运行单元测试：
```bash
go test ./internal/mockserver/... -v
```

运行覆盖率测试：
```bash
go test ./internal/mockserver/... -cover
```

## 示例

查看 `config/mocks.json` 文件了解完整的配置示例。

## 许可证

MIT License

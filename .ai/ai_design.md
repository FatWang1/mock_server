
希望 Mock Server 提供一个简洁的 API，便于初始化和添加规则：
```golang
package mockserver

import (
	"net/http"
	"time"
)

// Rule 定义单个 Mock 规则
type Rule struct {
	Method      string                 `json:"method"`        // HTTP 方法 (GET, POST, etc.)
	Path        string                 `json:"path"`          // URL 路径 (支持路径参数或简单前缀)
	QueryParams map[string]string      `json:"query_params"`  // 查询参数匹配
	Headers     map[string]string      `json:"headers"`       // 请求头匹配
	BodyPattern map[string]interface{} `json:"body_pattern"`  // 请求体 JSON 匹配 (简单键值对)

	StatusCode  int                    `json:"status_code"`   // 响应状态码
	ResponseHeaders map[string]string  `json:"response_headers"` // 响应头
	ResponseBody interface{}           `json:"response_body"` // 响应体 (可以是字符串或 struct)
	Delay       time.Duration          `json:"delay"`         // 响应延迟
}

// MockServer 是核心服务结构体
type MockServer struct {
	// 内部包含 http.Server 或 gin.Engine 实例
	rules []Rule
	// ... 其他内部状态
}

// New 创建一个新的 MockServer 实例
func New() *MockServer {
	// ... 初始化逻辑
}

// AddRule 添加单个 Mock 规则
func (ms *MockServer) AddRule(rule Rule) *MockServer {
	// ... 添加规则逻辑
}

// AddRulesFromConfigPath 从文件路径加载并添加规则
func (ms *MockServer) AddRulesFromConfigPath(configPath string) error {
	// ... 加载和解析逻辑
}

// Handler 返回一个 http.Handler 或 Gin 的 gin.HandlerFunc，方便集成
// Cursor 应根据实际需求选择返回类型，优先 Gin 的 HandlerFunc
func (ms *MockServer) Handler() http.HandlerFunc { // 或 gin.HandlerFunc
	return func(w http.ResponseWriter, r *http.Request) { // 或 gin.Context
		// ... 匹配请求、生成响应的核心逻辑
	}
}

// Start 启动独立的 Mock Server 监听服务
func (ms *MockServer) Start(addr string) error {
	// ... 启动 HTTP 服务器逻辑
}

// Stop 停止 Mock Server
func (ms *MockServer) Stop() error {
	// ... 停止逻辑
}
```

场景:
```golang
package main

import (
	"log"
	"your_project/internal/mockserver"
)

func main() {
	ms := mockserver.New()
	err := ms.AddRulesFromConfigPath("./config/mocks.json")
	if err != nil {
		log.Fatalf("无法加载 Mock 规则: %v", err)
	}

	log.Println("Mock Server 正在监听 :8081...")
	log.Fatal(ms.Start(":8081")) // 启动独立的 Mock Server
}
```

配置示例:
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
  },
  {
    "method": "GET",
    "path": "/api/status",
    "query_params": {
      "env": "prod"
    },
    "status_code": 200,
    "response_headers": {
      "Content-Type": "text/plain"
    },
    "response_body": "Service is running normally in Production"
  },
  {
    "method": "DELETE",
    "path": "/items/delete",
    "query_params": {
      "id": "123"
    },
    "status_code": 204
  }
]
```
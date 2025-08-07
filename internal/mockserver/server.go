package mockserver

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"sort"
	"sync"
	"time"

	"github.com/gin-gonic/gin"
)

// MockServer 是核心服务结构体
type MockServer struct {
	rules        []*Rule
	configLoader *ConfigLoader
	server       *http.Server
	mutex        sync.RWMutex
}

// New 创建一个新的 MockServer 实例
func New() *MockServer {
	return &MockServer{
		rules:        make([]*Rule, 0),
		configLoader: NewConfigLoader(),
	}
}

// AddRule 添加单个 Mock 规则
func (ms *MockServer) AddRule(rule *Rule) *MockServer {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	ms.rules = append(ms.rules, rule)
	ms.sortRules() // 按优先级排序
	return ms
}

// AddRules 添加多个 Mock 规则
func (ms *MockServer) AddRules(rules []*Rule) *MockServer {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	ms.rules = append(ms.rules, rules...)
	ms.sortRules() // 按优先级排序
	return ms
}

// AddRulesFromConfigPath 从文件路径加载并添加规则
func (ms *MockServer) AddRulesFromConfigPath(configPath string) error {
	rules, err := ms.configLoader.LoadRulesFromFile(configPath)
	if err != nil {
		return fmt.Errorf("failed to load rules from config: %w", err)
	}

	ms.AddRules(rules)
	return nil
}

// AddRulesFromJSON 从 JSON 字符串加载并添加规则
func (ms *MockServer) AddRulesFromJSON(jsonData string) error {
	rules, err := ms.configLoader.LoadRulesFromJSON(jsonData)
	if err != nil {
		return fmt.Errorf("failed to load rules from JSON: %w", err)
	}

	ms.AddRules(rules)
	return nil
}

// ClearRules 清空所有规则
func (ms *MockServer) ClearRules() {
	ms.mutex.Lock()
	defer ms.mutex.Unlock()

	ms.rules = make([]*Rule, 0)
}

// GetRules 获取所有规则 (只读)
func (ms *MockServer) GetRules() []*Rule {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	rules := make([]*Rule, len(ms.rules))
	copy(rules, ms.rules)
	return rules
}

// sortRules 按优先级排序规则
func (ms *MockServer) sortRules() {
	sort.Slice(ms.rules, func(i, j int) bool {
		return ms.rules[i].GetPriority() > ms.rules[j].GetPriority()
	})
}

// findMatchingRule 查找匹配的规则
func (ms *MockServer) findMatchingRule(req *http.Request) (*Rule, error) {
	ms.mutex.RLock()
	defer ms.mutex.RUnlock()

	for _, rule := range ms.rules {
		matched, err := rule.MatchRequest(req)
		if err != nil {
			return nil, fmt.Errorf("error matching rule: %w", err)
		}
		if matched {
			return rule, nil
		}
	}

	return nil, nil // 没有找到匹配的规则
}

// Handler 返回一个 http.HandlerFunc，方便集成
func (ms *MockServer) Handler() http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 查找匹配的规则
		rule, err := ms.findMatchingRule(r)
		if err != nil {
			log.Printf("Error finding matching rule: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}

		// 如果没有找到匹配的规则，返回 404
		if rule == nil {
			http.NotFound(w, r)
			return
		}

		// 生成并发送响应
		response := FromRule(rule)
		if err := response.WriteToResponse(w); err != nil {
			log.Printf("Error writing response: %v", err)
			http.Error(w, "Internal Server Error", http.StatusInternalServerError)
			return
		}
	}
}

// GinHandler 返回 Gin 中间件函数
func (ms *MockServer) GinHandler() func(c *gin.Context) {
	return func(c *gin.Context) {
		// 将 Gin 的请求转换为标准 http.Request
		req := c.Request

		// 查找匹配的规则
		rule, err := ms.findMatchingRule(req)
		if err != nil {
			log.Printf("Error finding matching rule: %v", err)
			c.JSON(http.StatusInternalServerError, gin.H{"error": "Internal Server Error"})
			return
		}

		// 如果没有找到匹配的规则，继续到下一个中间件
		if rule == nil {
			c.Next()
			return
		}

		// 生成并发送响应
		response := FromRule(rule)

		// 设置响应头（必须在状态码设置之前）
		for key, value := range response.ResponseHeaders {
			c.Header(key, value)
		}

		// 应用延迟
		if response.Delay > 0 {
			time.Sleep(response.Delay)
		}

		// 设置状态码
		if response.StatusCode == 0 {
			response.StatusCode = http.StatusOK
		}

		// 发送响应体
		if response.ResponseBody != nil {
			// 检查是否已经设置了 Content-Type
			contentType := c.GetHeader("Content-Type")
			if contentType == "" {
				// 根据响应体类型自动设置 Content-Type
				switch response.ResponseBody.(type) {
				case string:
					c.Header("Content-Type", "text/plain; charset=utf-8")
					c.String(response.StatusCode, response.ResponseBody.(string))
				default:
					c.JSON(response.StatusCode, response.ResponseBody)
				}
			} else {
				// 如果已经设置了 Content-Type，使用 Data 方法避免覆盖
				switch response.ResponseBody.(type) {
				case string:
					c.Data(response.StatusCode, contentType, []byte(response.ResponseBody.(string)))
				default:
					// 对于 JSON 数据，需要手动序列化
					jsonData, err := json.Marshal(response.ResponseBody)
					if err != nil {
						c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to serialize response"})
						c.Abort()
						return
					}
					c.Data(response.StatusCode, contentType, jsonData)
				}
			}
		} else {
			c.Status(response.StatusCode)
		}

		// 阻止继续执行后续中间件
		c.Abort()
	}
}

// Start 启动独立的 Mock Server 监听服务
func (ms *MockServer) Start(addr string) error {
	if addr == "" {
		addr = ":8080"
	}

	ms.server = &http.Server{
		Addr:    addr,
		Handler: ms.Handler(),
	}

	log.Printf("Mock Server starting on %s", addr)
	return ms.server.ListenAndServe()
}

// StartWithContext 启动服务并支持优雅关闭
func (ms *MockServer) StartWithContext(ctx context.Context, addr string) error {
	if addr == "" {
		addr = ":8080"
	}

	ms.server = &http.Server{
		Addr:    addr,
		Handler: ms.Handler(),
	}

	// 在 goroutine 中启动服务器
	go func() {
		log.Printf("Mock Server starting on %s", addr)
		if err := ms.server.ListenAndServe(); err != nil && err != http.ErrServerClosed {
			log.Printf("Server error: %v", err)
		}
	}()

	// 等待上下文取消
	<-ctx.Done()

	// 优雅关闭
	log.Println("Shutting down Mock Server...")
	return ms.server.Shutdown(context.Background())
}

// Stop 停止 Mock Server
func (ms *MockServer) Stop() error {
	if ms.server != nil {
		return ms.server.Shutdown(context.Background())
	}
	return nil
}

// WatchConfig 监听配置文件变化并自动重载
func (ms *MockServer) WatchConfig(configPath string) {
	ms.configLoader.WatchConfigFile(configPath, func(rules []*Rule, err error) {
		if err != nil {
			log.Printf("Error reloading config: %v", err)
			return
		}

		log.Println("Reloading configuration...")
		ms.mutex.Lock()
		ms.rules = rules
		ms.sortRules()
		ms.mutex.Unlock()
		log.Println("Configuration reloaded successfully")
	})
}

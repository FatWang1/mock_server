package mockserver

import (
	"encoding/json"
	"fmt"
	"net/http"
	"strings"
	"time"
)

// Rule 定义单个 Mock 规则
type Rule struct {
	Method      string                 `json:"method"`       // HTTP 方法 (GET, POST, etc.)
	Path        string                 `json:"path"`         // URL 路径 (支持路径参数或简单前缀)
	QueryParams map[string]string      `json:"query_params"` // 查询参数匹配
	Headers     map[string]string      `json:"headers"`      // 请求头匹配
	BodyPattern map[string]interface{} `json:"body_pattern"` // 请求体 JSON 匹配 (简单键值对)

	StatusCode      int               `json:"status_code"`      // 响应状态码
	ResponseHeaders map[string]string `json:"response_headers"` // 响应头
	ResponseBody    interface{}       `json:"response_body"`    // 响应体 (可以是字符串或 struct)
	Delay           time.Duration     `json:"delay"`            // 响应延迟
}

// MatchRequest 检查请求是否匹配当前规则
func (r *Rule) MatchRequest(req *http.Request) (bool, error) {
	// 1. 检查 HTTP 方法
	if r.Method != "" && strings.ToUpper(r.Method) != strings.ToUpper(req.Method) {
		return false, nil
	}

	// 2. 检查路径
	if r.Path != "" && !r.matchPath(req.URL.Path) {
		return false, nil
	}

	// 3. 检查查询参数
	if len(r.QueryParams) > 0 && !r.matchQueryParams(req.URL.Query()) {
		return false, nil
	}

	// 4. 检查请求头
	if len(r.Headers) > 0 && !r.matchHeaders(req.Header) {
		return false, nil
	}

	// 5. 检查请求体 (仅对 POST, PUT, PATCH 等方法)
	if len(r.BodyPattern) > 0 && (req.Method == "POST" || req.Method == "PUT" || req.Method == "PATCH") {
		if !r.matchBody(req) {
			return false, nil
		}
	}

	return true, nil
}

// matchPath 检查路径是否匹配
func (r *Rule) matchPath(requestPath string) bool {
	// 精确匹配
	if r.Path == requestPath {
		return true
	}

	// 前缀匹配 (以 * 结尾)
	if strings.HasSuffix(r.Path, "/*") {
		prefix := strings.TrimSuffix(r.Path, "/*")
		return strings.HasPrefix(requestPath, prefix)
	}

	// 路径参数匹配 (简单实现，支持 :id 格式)
	if strings.Contains(r.Path, ":") {
		return r.matchPathWithParams(requestPath)
	}

	return false
}

// matchPathWithParams 检查带参数的路径匹配
func (r *Rule) matchPathWithParams(requestPath string) bool {
	ruleParts := strings.Split(r.Path, "/")
	requestParts := strings.Split(requestPath, "/")

	if len(ruleParts) != len(requestParts) {
		return false
	}

	for i, rulePart := range ruleParts {
		if strings.HasPrefix(rulePart, ":") {
			// 参数部分，任何值都匹配
			continue
		}
		if rulePart != requestParts[i] {
			return false
		}
	}

	return true
}

// matchQueryParams 检查查询参数是否匹配
func (r *Rule) matchQueryParams(queryParams map[string][]string) bool {
	for key, expectedValue := range r.QueryParams {
		values, exists := queryParams[key]
		if !exists {
			return false
		}

		// 检查是否有匹配的值
		found := false
		for _, value := range values {
			if value == expectedValue {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// matchHeaders 检查请求头是否匹配
func (r *Rule) matchHeaders(headers map[string][]string) bool {
	for key, expectedValue := range r.Headers {
		values, exists := headers[key]
		if !exists {
			return false
		}

		// 检查是否有匹配的值
		found := false
		for _, value := range values {
			if value == expectedValue {
				found = true
				break
			}
		}
		if !found {
			return false
		}
	}
	return true
}

// matchBody 检查请求体是否匹配
func (r *Rule) matchBody(req *http.Request) bool {
	if req.Body == nil {
		return len(r.BodyPattern) == 0
	}

	var requestBody map[string]interface{}
	if err := json.NewDecoder(req.Body).Decode(&requestBody); err != nil {
		return false
	}

	// 检查规则中定义的每个字段是否存在于请求体中且值匹配
	for key, expectedValue := range r.BodyPattern {
		actualValue, exists := requestBody[key]
		if !exists {
			return false
		}
		if fmt.Sprintf("%v", actualValue) != fmt.Sprintf("%v", expectedValue) {
			return false
		}
	}

	return true
}

// GetPriority 获取规则的优先级 (用于排序)
func (r *Rule) GetPriority() int {
	priority := 0

	// 路径越具体，优先级越高
	if r.Path != "" {
		priority += 10
		if !strings.Contains(r.Path, "*") && !strings.Contains(r.Path, ":") {
			priority += 5 // 精确路径匹配
		}
	}

	// 查询参数越多，优先级越高
	priority += len(r.QueryParams) * 2

	// 请求头越多，优先级越高
	priority += len(r.Headers) * 2

	// 请求体模式越多，优先级越高
	priority += len(r.BodyPattern) * 3

	return priority
}

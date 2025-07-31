package mockserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"testing"
)

func TestRule_MatchRequest(t *testing.T) {
	tests := []struct {
		name     string
		rule     *Rule
		request  *http.Request
		expected bool
	}{
		{
			name: "精确路径匹配",
			rule: &Rule{
				Method: "GET",
				Path:   "/users/1",
			},
			request:  createRequest("GET", "/users/1", nil, nil, nil),
			expected: true,
		},
		{
			name: "方法不匹配",
			rule: &Rule{
				Method: "POST",
				Path:   "/users/1",
			},
			request:  createRequest("GET", "/users/1", nil, nil, nil),
			expected: false,
		},
		{
			name: "路径不匹配",
			rule: &Rule{
				Method: "GET",
				Path:   "/users/1",
			},
			request:  createRequest("GET", "/users/2", nil, nil, nil),
			expected: false,
		},
		{
			name: "查询参数匹配",
			rule: &Rule{
				Method:      "GET",
				Path:        "/api/status",
				QueryParams: map[string]string{"env": "dev"},
			},
			request:  createRequest("GET", "/api/status?env=dev", nil, nil, nil),
			expected: true,
		},
		{
			name: "查询参数不匹配",
			rule: &Rule{
				Method:      "GET",
				Path:        "/api/status",
				QueryParams: map[string]string{"env": "dev"},
			},
			request:  createRequest("GET", "/api/status?env=prod", nil, nil, nil),
			expected: false,
		},
		{
			name: "请求头匹配",
			rule: &Rule{
				Method:  "POST",
				Path:    "/auth/login",
				Headers: map[string]string{"Authorization": "Bearer test-token"},
			},
			request:  createRequest("POST", "/auth/login", nil, map[string]string{"Authorization": "Bearer test-token"}, nil),
			expected: true,
		},
		{
			name: "请求头不匹配",
			rule: &Rule{
				Method:  "POST",
				Path:    "/auth/login",
				Headers: map[string]string{"Authorization": "Bearer test-token"},
			},
			request:  createRequest("POST", "/auth/login", nil, map[string]string{"Authorization": "Bearer wrong-token"}, nil),
			expected: false,
		},
		{
			name: "请求体匹配",
			rule: &Rule{
				Method:      "POST",
				Path:        "/users",
				BodyPattern: map[string]interface{}{"name": "Jane Doe"},
			},
			request:  createRequest("POST", "/users", map[string]interface{}{"name": "Jane Doe", "age": 30}, nil, nil),
			expected: true,
		},
		{
			name: "请求体不匹配",
			rule: &Rule{
				Method:      "POST",
				Path:        "/users",
				BodyPattern: map[string]interface{}{"name": "Jane Doe"},
			},
			request:  createRequest("POST", "/users", map[string]interface{}{"name": "John Doe"}, nil, nil),
			expected: false,
		},
		{
			name: "路径参数匹配",
			rule: &Rule{
				Method: "GET",
				Path:   "/api/users/:id",
			},
			request:  createRequest("GET", "/api/users/123", nil, nil, nil),
			expected: true,
		},
		{
			name: "通配符路径匹配",
			rule: &Rule{
				Method: "GET",
				Path:   "/api/*",
			},
			request:  createRequest("GET", "/api/users/123", nil, nil, nil),
			expected: true,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			matched, err := tt.rule.MatchRequest(tt.request)
			if err != nil {
				t.Errorf("MatchRequest() error = %v", err)
				return
			}
			if matched != tt.expected {
				t.Errorf("MatchRequest() = %v, want %v", matched, tt.expected)
			}
		})
	}
}

func TestRule_GetPriority(t *testing.T) {
	tests := []struct {
		name     string
		rule     *Rule
		expected int
	}{
		{
			name: "基础规则优先级",
			rule: &Rule{
				Method: "GET",
				Path:   "/users/1",
			},
			expected: 15, // 10 (路径) + 5 (精确匹配)
		},
		{
			name: "带查询参数的规则优先级",
			rule: &Rule{
				Method:      "GET",
				Path:        "/api/status",
				QueryParams: map[string]string{"env": "dev"},
			},
			expected: 17, // 10 (路径) + 5 (精确匹配) + 2 (查询参数)
		},
		{
			name: "带请求头的规则优先级",
			rule: &Rule{
				Method:  "POST",
				Path:    "/auth/login",
				Headers: map[string]string{"Authorization": "Bearer token"},
			},
			expected: 17, // 10 (路径) + 5 (精确匹配) + 2 (请求头)
		},
		{
			name: "带请求体的规则优先级",
			rule: &Rule{
				Method:      "POST",
				Path:        "/users",
				BodyPattern: map[string]interface{}{"name": "test"},
			},
			expected: 18, // 10 (路径) + 5 (精确匹配) + 3 (请求体)
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			priority := tt.rule.GetPriority()
			if priority != tt.expected {
				t.Errorf("GetPriority() = %v, want %v", priority, tt.expected)
			}
		})
	}
}

// 辅助函数：创建测试请求
func createRequest(method, path string, body map[string]interface{}, headers map[string]string, queryParams map[string]string) *http.Request {
	var bodyBytes []byte
	if body != nil {
		bodyBytes, _ = json.Marshal(body)
	}

	req, _ := http.NewRequest(method, path, bytes.NewBuffer(bodyBytes))

	// 设置查询参数
	if queryParams != nil {
		q := req.URL.Query()
		for key, value := range queryParams {
			q.Add(key, value)
		}
		req.URL.RawQuery = q.Encode()
	}

	// 设置请求头
	if headers != nil {
		for key, value := range headers {
			req.Header.Set(key, value)
		}
	}

	return req
}

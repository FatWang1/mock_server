package mockserver

import (
	"bytes"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestMockServer_Handler(t *testing.T) {
	// 创建 Mock Server
	ms := New()

	// 添加测试规则
	ms.AddRule(&Rule{
		Method:     "GET",
		Path:       "/test/get",
		StatusCode: 200,
		ResponseBody: map[string]interface{}{
			"message": "Hello GET",
		},
	})

	ms.AddRule(&Rule{
		Method: "POST",
		Path:   "/test/post",
		BodyPattern: map[string]interface{}{
			"name": "TestUser",
		},
		StatusCode: 201,
		ResponseBody: map[string]interface{}{
			"id": 123,
		},
	})

	ms.AddRule(&Rule{
		Method: "GET",
		Path:   "/test/query",
		QueryParams: map[string]string{
			"status": "active",
		},
		StatusCode:   200,
		ResponseBody: "Active Status",
	})

	ms.AddRule(&Rule{
		Method: "GET",
		Path:   "/test/header",
		Headers: map[string]string{
			"X-Custom-Header": "value",
		},
		StatusCode: 200,
		ResponseBody: map[string]interface{}{
			"header_matched": true,
		},
	})

	ms.AddRule(&Rule{
		Method:     "GET",
		Path:       "/test/error",
		StatusCode: 403,
		ResponseHeaders: map[string]string{
			"X-Error-Code": "AUTH_FAILED",
		},
		ResponseBody: "Forbidden",
	})

	ms.AddRule(&Rule{
		Method:       "GET",
		Path:         "/test/delay",
		StatusCode:   200,
		Delay:        100 * time.Millisecond, // 使用较短的延迟用于测试
		ResponseBody: "Delayed Response",
	})

	tests := []struct {
		name           string
		method         string
		path           string
		body           map[string]interface{}
		headers        map[string]string
		queryParams    map[string]string
		expectedStatus int
		expectedBody   string
		checkDelay     bool
	}{
		{
			name:           "基本 GET 请求匹配",
			method:         "GET",
			path:           "/test/get",
			expectedStatus: 200,
			expectedBody:   `{"message":"Hello GET"}`,
		},
		{
			name:           "POST 请求与 JSON 体匹配",
			method:         "POST",
			path:           "/test/post",
			body:           map[string]interface{}{"name": "TestUser", "age": 30},
			expectedStatus: 201,
			expectedBody:   `{"id":123}`,
		},
		{
			name:           "POST 请求体不匹配",
			method:         "POST",
			path:           "/test/post",
			body:           map[string]interface{}{"name": "OtherUser"},
			expectedStatus: 404,
		},
		{
			name:           "查询参数匹配",
			method:         "GET",
			path:           "/test/query",
			queryParams:    map[string]string{"status": "active"},
			expectedStatus: 200,
			expectedBody:   "Active Status",
		},
		{
			name:           "查询参数不匹配",
			method:         "GET",
			path:           "/test/query",
			queryParams:    map[string]string{"status": "inactive"},
			expectedStatus: 404,
		},
		{
			name:           "请求头匹配",
			method:         "GET",
			path:           "/test/header",
			headers:        map[string]string{"X-Custom-Header": "value"},
			expectedStatus: 200,
			expectedBody:   `{"header_matched":true}`,
		},
		{
			name:           "请求头不匹配",
			method:         "GET",
			path:           "/test/header",
			headers:        map[string]string{"X-Custom-Header": "wrong"},
			expectedStatus: 404,
		},
		{
			name:           "自定义状态码和响应头",
			method:         "GET",
			path:           "/test/error",
			expectedStatus: 403,
			expectedBody:   "Forbidden",
		},
		{
			name:           "延迟响应",
			method:         "GET",
			path:           "/test/delay",
			expectedStatus: 200,
			expectedBody:   "Delayed Response",
			checkDelay:     true,
		},
		{
			name:           "无匹配规则",
			method:         "GET",
			path:           "/not/found",
			expectedStatus: 404,
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			// 创建请求
			var bodyBytes []byte
			if tt.body != nil {
				bodyBytes, _ = json.Marshal(tt.body)
			}

			// 构建 URL
			url := tt.path
			if len(tt.queryParams) > 0 {
				url += "?"
				for key, value := range tt.queryParams {
					if url[len(url)-1] != '?' {
						url += "&"
					}
					url += key + "=" + value
				}
			}

			req, err := http.NewRequest(tt.method, url, bytes.NewBuffer(bodyBytes))
			if err != nil {
				t.Fatalf("Failed to create request: %v", err)
			}

			// 设置请求头
			if tt.headers != nil {
				for key, value := range tt.headers {
					req.Header.Set(key, value)
				}
			}

			// 创建响应记录器
			rr := httptest.NewRecorder()

			// 记录开始时间（用于延迟测试）
			start := time.Now()

			// 执行请求
			ms.Handler()(rr, req)

			// 检查延迟
			if tt.checkDelay {
				elapsed := time.Since(start)
				if elapsed < 100*time.Millisecond {
					t.Errorf("Expected delay of at least 100ms, got %v", elapsed)
				}
			}

			// 检查状态码
			if rr.Code != tt.expectedStatus {
				t.Errorf("Expected status code %d, got %d", tt.expectedStatus, rr.Code)
			}

			// 检查响应体
			if tt.expectedBody != "" {
				body := strings.TrimSpace(rr.Body.String())
				expectedBody := strings.TrimSpace(tt.expectedBody)
				if body != expectedBody {
					t.Errorf("Expected body '%s', got '%s'", expectedBody, body)
				}
			}

			// 检查响应头（对于错误测试）
			if tt.name == "自定义状态码和响应头" {
				if rr.Header().Get("X-Error-Code") != "AUTH_FAILED" {
					t.Errorf("Expected header X-Error-Code=AUTH_FAILED, got %s", rr.Header().Get("X-Error-Code"))
				}
			}
		})
	}
}

func TestMockServer_AddRulesFromJSON(t *testing.T) {
	ms := New()

	jsonData := `[
		{
			"method": "GET",
			"path": "/json/test",
			"status_code": 200,
			"response_body": {"message": "JSON loaded"}
		}
	]`

	err := ms.AddRulesFromJSON(jsonData)
	if err != nil {
		t.Fatalf("Failed to add rules from JSON: %v", err)
	}

	// 测试规则是否生效
	req, _ := http.NewRequest("GET", "/json/test", nil)
	rr := httptest.NewRecorder()

	ms.Handler()(rr, req)

	if rr.Code != 200 {
		t.Errorf("Expected status code 200, got %d", rr.Code)
	}

	expectedBody := `{"message":"JSON loaded"}`
	if strings.TrimSpace(rr.Body.String()) != expectedBody {
		t.Errorf("Expected body '%s', got '%s'", expectedBody, strings.TrimSpace(rr.Body.String()))
	}
}

func TestMockServer_RulePriority(t *testing.T) {
	ms := New()

	// 添加通用规则
	ms.AddRule(&Rule{
		Method:       "GET",
		Path:         "/api/*",
		StatusCode:   200,
		ResponseBody: "Generic API response",
	})

	// 添加更具体的规则
	ms.AddRule(&Rule{
		Method:       "GET",
		Path:         "/api/users",
		StatusCode:   200,
		ResponseBody: "Specific users response",
	})

	// 测试应该匹配更具体的规则
	req, _ := http.NewRequest("GET", "/api/users", nil)
	rr := httptest.NewRecorder()

	ms.Handler()(rr, req)

	expectedBody := "Specific users response"
	if rr.Body.String() != expectedBody {
		t.Errorf("Expected body '%s', got '%s'", expectedBody, rr.Body.String())
	}
}

func TestMockServer_ContentTypeHeaders(t *testing.T) {
	ms := New()

	// 测试自定义 Content-Type
	ms.AddRule(&Rule{
		Method:     "GET",
		Path:       "/test/json",
		StatusCode: 200,
		ResponseHeaders: map[string]string{
			"Content-Type": "application/json; charset=utf-8",
			"X-Custom":     "test-value",
		},
		ResponseBody: map[string]interface{}{
			"message": "JSON response",
		},
	})

	// 测试自定义 Content-Type 为 text/plain
	ms.AddRule(&Rule{
		Method:     "GET",
		Path:       "/test/text",
		StatusCode: 200,
		ResponseHeaders: map[string]string{
			"Content-Type": "text/plain; charset=utf-8",
		},
		ResponseBody: "Plain text response",
	})

	// 测试自动设置 Content-Type
	ms.AddRule(&Rule{
		Method:     "GET",
		Path:       "/test/auto",
		StatusCode: 200,
		ResponseBody: map[string]interface{}{
			"message": "Auto JSON",
		},
	})

	tests := []struct {
		name           string
		path           string
		expectedCT     string
		expectedCustom string
	}{
		{
			name:           "自定义 JSON Content-Type",
			path:           "/test/json",
			expectedCT:     "application/json; charset=utf-8",
			expectedCustom: "test-value",
		},
		{
			name:           "自定义 text/plain Content-Type",
			path:           "/test/text",
			expectedCT:     "text/plain; charset=utf-8",
			expectedCustom: "",
		},
		{
			name:           "自动设置 Content-Type",
			path:           "/test/auto",
			expectedCT:     "application/json; charset=utf-8",
			expectedCustom: "",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			req, _ := http.NewRequest("GET", tt.path, nil)
			rr := httptest.NewRecorder()

			ms.Handler()(rr, req)

			// 检查 Content-Type
			contentType := rr.Header().Get("Content-Type")
			if contentType != tt.expectedCT {
				t.Errorf("Expected Content-Type '%s', got '%s'", tt.expectedCT, contentType)
			}

			// 检查自定义头
			if tt.expectedCustom != "" {
				customHeader := rr.Header().Get("X-Custom")
				if customHeader != tt.expectedCustom {
					t.Errorf("Expected X-Custom header '%s', got '%s'", tt.expectedCustom, customHeader)
				}
			}
		})
	}
}

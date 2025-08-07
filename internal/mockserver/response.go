package mockserver

import (
	"encoding/json"
	"net/http"
	"time"
)

// Response 定义 Mock 响应
type Response struct {
	StatusCode      int               `json:"status_code"`
	ResponseHeaders map[string]string `json:"response_headers"`
	ResponseBody    interface{}       `json:"response_body"`
	Delay           time.Duration     `json:"delay"`
}

// NewResponse 创建新的响应
func NewResponse(statusCode int, headers map[string]string, body interface{}, delay time.Duration) *Response {
	return &Response{
		StatusCode:      statusCode,
		ResponseHeaders: headers,
		ResponseBody:    body,
		Delay:           delay,
	}
}

// WriteToResponse 将响应写入 HTTP 响应
func (r *Response) WriteToResponse(w http.ResponseWriter) error {
	// 1. 应用延迟
	if r.Delay > 0 {
		time.Sleep(r.Delay)
	}

	// 2. 设置响应头（必须在 WriteHeader 之前）
	for key, value := range r.ResponseHeaders {
		w.Header().Set(key, value)
	}

	// 3. 如果没有设置 Content-Type，根据响应体类型自动设置
	if w.Header().Get("Content-Type") == "" {
		if r.ResponseBody != nil {
			switch r.ResponseBody.(type) {
			case string:
				w.Header().Set("Content-Type", "text/plain; charset=utf-8")
			default:
				w.Header().Set("Content-Type", "application/json; charset=utf-8")
			}
		}
	}

	// 4. 设置状态码（必须在所有 Header 设置之后）
	if r.StatusCode == 0 {
		r.StatusCode = http.StatusOK
	}
	w.WriteHeader(r.StatusCode)

	// 5. 写入响应体
	if r.ResponseBody != nil {
		switch body := r.ResponseBody.(type) {
		case string:
			w.Write([]byte(body))
		case []byte:
			w.Write(body)
		default:
			// 尝试 JSON 序列化
			if err := json.NewEncoder(w).Encode(body); err != nil {
				return err
			}
		}
	}

	return nil
}

// FromRule 从规则创建响应
func FromRule(rule *Rule) *Response {
	return &Response{
		StatusCode:      rule.StatusCode,
		ResponseHeaders: rule.ResponseHeaders,
		ResponseBody:    rule.ResponseBody,
		Delay:           rule.Delay,
	}
}

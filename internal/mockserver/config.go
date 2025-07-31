package mockserver

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"os"
	"time"
)

// ConfigLoader 配置加载器
type ConfigLoader struct{}

// NewConfigLoader 创建新的配置加载器
func NewConfigLoader() *ConfigLoader {
	return &ConfigLoader{}
}

// LoadRulesFromFile 从文件加载规则
func (cl *ConfigLoader) LoadRulesFromFile(filePath string) ([]*Rule, error) {
	// 读取文件
	data, err := ioutil.ReadFile(filePath)
	if err != nil {
		return nil, fmt.Errorf("failed to read config file: %w", err)
	}

	// 解析 JSON
	var rules []*Rule
	if err := cl.parseRulesJSON(data, &rules); err != nil {
		return nil, fmt.Errorf("failed to parse config file: %w", err)
	}

	// 验证规则
	for i, rule := range rules {
		if err := cl.validateRule(rule); err != nil {
			return nil, fmt.Errorf("invalid rule at index %d: %w", i, err)
		}
	}

	return rules, nil
}

// parseRulesJSON 解析规则 JSON，处理 delay 字段
func (cl *ConfigLoader) parseRulesJSON(data []byte, rules *[]*Rule) error {
	// 先解析为临时结构体
	var tempRules []struct {
		Method          string                 `json:"method"`
		Path            string                 `json:"path"`
		QueryParams     map[string]string      `json:"query_params"`
		Headers         map[string]string      `json:"headers"`
		BodyPattern     map[string]interface{} `json:"body_pattern"`
		StatusCode      int                    `json:"status_code"`
		ResponseHeaders map[string]string      `json:"response_headers"`
		ResponseBody    interface{}            `json:"response_body"`
		Delay           string                 `json:"delay"`
	}

	if err := json.Unmarshal(data, &tempRules); err != nil {
		return err
	}

	// 转换为 Rule 结构体
	*rules = make([]*Rule, len(tempRules))
	for i, temp := range tempRules {
		rule := &Rule{
			Method:          temp.Method,
			Path:            temp.Path,
			QueryParams:     temp.QueryParams,
			Headers:         temp.Headers,
			BodyPattern:     temp.BodyPattern,
			StatusCode:      temp.StatusCode,
			ResponseHeaders: temp.ResponseHeaders,
			ResponseBody:    temp.ResponseBody,
		}

		// 解析 delay 字段
		if temp.Delay != "" {
			duration, err := time.ParseDuration(temp.Delay)
			if err != nil {
				return fmt.Errorf("invalid delay format at rule %d: %w", i, err)
			}
			rule.Delay = duration
		}

		(*rules)[i] = rule
	}

	return nil
}

// LoadRulesFromJSON 从 JSON 字符串加载规则
func (cl *ConfigLoader) LoadRulesFromJSON(jsonData string) ([]*Rule, error) {
	var rules []*Rule
	if err := cl.parseRulesJSON([]byte(jsonData), &rules); err != nil {
		return nil, fmt.Errorf("failed to parse JSON: %w", err)
	}

	// 验证规则
	for i, rule := range rules {
		if err := cl.validateRule(rule); err != nil {
			return nil, fmt.Errorf("invalid rule at index %d: %w", i, err)
		}
	}

	return rules, nil
}

// SaveRulesToFile 保存规则到文件
func (cl *ConfigLoader) SaveRulesToFile(rules []*Rule, filePath string) error {
	data, err := json.MarshalIndent(rules, "", "  ")
	if err != nil {
		return fmt.Errorf("failed to marshal rules: %w", err)
	}

	if err := ioutil.WriteFile(filePath, data, 0644); err != nil {
		return fmt.Errorf("failed to write config file: %w", err)
	}

	return nil
}

// validateRule 验证单个规则
func (cl *ConfigLoader) validateRule(rule *Rule) error {
	// 检查必需字段
	if rule.Method == "" {
		return fmt.Errorf("method is required")
	}

	if rule.Path == "" {
		return fmt.Errorf("path is required")
	}

	// 验证 HTTP 方法
	validMethods := map[string]bool{
		"GET":     true,
		"POST":    true,
		"PUT":     true,
		"DELETE":  true,
		"PATCH":   true,
		"HEAD":    true,
		"OPTIONS": true,
	}

	if !validMethods[rule.Method] {
		return fmt.Errorf("invalid HTTP method: %s", rule.Method)
	}

	// 验证状态码
	if rule.StatusCode != 0 && (rule.StatusCode < 100 || rule.StatusCode > 599) {
		return fmt.Errorf("invalid status code: %d", rule.StatusCode)
	}

	// 验证延迟
	if rule.Delay < 0 {
		return fmt.Errorf("delay cannot be negative")
	}

	return nil
}

// WatchConfigFile 监听配置文件变化 (简单实现)
func (cl *ConfigLoader) WatchConfigFile(filePath string, callback func([]*Rule, error)) {
	go func() {
		var lastModTime time.Time

		for {
			fileInfo, err := os.Stat(filePath)
			if err != nil {
				callback(nil, err)
				time.Sleep(5 * time.Second)
				continue
			}

			if fileInfo.ModTime().After(lastModTime) {
				rules, err := cl.LoadRulesFromFile(filePath)
				callback(rules, err)
				lastModTime = fileInfo.ModTime()
			}

			time.Sleep(2 * time.Second)
		}
	}()
}

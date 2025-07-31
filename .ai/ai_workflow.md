# Mock Server 项目开发工作流

本工作流结合《ai_design.md》《ai_guide.md》《ai_test.md》三份文档，细化 Mock Server 项目的完整开发、集成与测试流程，确保功能、可维护性与可测试性。

---

## Step 1: 设计与实现

1. **核心结构体与API设计**
   - 设计 `Rule`、`MockServer` 等核心结构体，支持多维度请求匹配（方法、路径、参数、头、体等）。
   - 参考 ai_design.md，定义如下主要字段和方法：
     - Rule: method, path, query_params, headers, body_pattern, status_code, response_headers, response_body, delay
     - MockServer: AddRule, AddRulesFromConfigPath, Handler, Start, Stop
   - 明确每个字段的含义和作用，支持灵活扩展。

2. **目录结构与文件分工**
   - 遵循 ai_guide.md 建议，采用如下结构：
     ```
     /mockserver_project
     ├── main.go
     ├── go.mod
     ├── internal/
     │   └── mockserver/
     │       ├── server.go      # HTTP 监听与路由
     │       ├── rule.go        # 规则结构体与匹配逻辑
     │       ├── response.go    # 响应结构体与生成逻辑
     │       └── config.go      # 配置加载与解析
     └── config/
         └── mocks.json        # 示例 Mock 规则配置
     ```

3. **规则匹配与响应生成**
   - 在 rule.go 实现多维度匹配算法，支持优先级（如更具体规则优先）。
   - 在 response.go 实现响应生成，包括状态码、头、体、延迟。
   - 详细描述匹配优先级和冲突解决策略。

---

## Step 2: 配置与集成

1. **配置文件加载**
   - 在 config.go 实现从 JSON/YAML 文件加载规则，支持热加载或重载（如有需要）。
   - 约定配置文件格式，见 ai_design.md 示例。

2. **API 集成与启动方式**
   - 提供 Gin 中间件和独立 HTTP 服务两种集成方式。
   - 在 main.go 提供启动示例。
   - 说明如何作为中间件集成到现有项目，或独立启动监听端口。

---

## Step 3: 测试与验证

1. **单元测试**
   - 在 internal/mockserver/ 下为 rule.go、response.go 等核心逻辑编写单元测试。
   - 覆盖路径、方法、参数、头、体等多维度匹配，响应生成等。
   - 参考 ai_test.md，确保测试覆盖所有边界和异常情况。

2. **集成测试**
   - 使用 net/http/httptest，模拟真实 HTTP 请求，验证端到端行为。
   - 覆盖 GET/POST/DELETE、参数、头、体、延迟、优先级、无匹配等场景。
   - 验证配置文件加载、响应头与状态码、延迟等。

3. **自动化与覆盖率**
   - 使用 `go test` 自动化测试，生成覆盖率报告。
   - 测试报告需包含：测试总数、通过/失败数、失败详情、覆盖率。

---

## Step 4: 文档与示例

1. **README 与开发文档**
   - 说明项目目标、核心功能、API 设计、配置文件格式、集成方式。
   - 提供配置文件示例和常见用法场景。

2. **配置与启动示例**
   - 提供 main.go 启动示例，展示如何加载配置、添加规则、启动服务。
   - 提供 config/mocks.json 配置示例。

---

## 总结

- 按照上述四大步骤推进 Mock Server 项目开发，确保功能完整、易于集成、可维护、可测试。
- 每一步均需结合 ai_design、ai_guide、ai_test 的详细要求，确保设计合理、实现健壮、测试充分。
- 强调自动化测试和代码覆盖率，保证核心逻辑的健壮性和可扩展性。
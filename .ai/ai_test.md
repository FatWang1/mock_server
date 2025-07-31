QA 测试与功能测试文档 for Mock Server 生成项目
1. 测试目标
本测试文档旨在指导 Cursor AI 对其生成的 Go Mock Server 项目进行自动化测试，确保以下目标：

功能完整性: 验证 Mock Server 能够根据定义的规则，正确匹配不同类型的 HTTP 请求。

响应准确性: 验证 Mock Server 能够根据匹配到的规则，返回正确的 HTTP 状态码、响应头和响应体。

易用性与集成性: 验证 Mock Server 的 API 易于使用，并且能作为 Gin 中间件或独立服务正确运行。

健壮性: 验证在非法输入或无匹配规则时，Mock Server 能够优雅地处理。

2. 测试策略
Cursor 将采用以下测试策略：

单元测试 (Unit Tests): 针对 internal/mockserver/rule.go 中的规则匹配逻辑、response.go 中的响应生成逻辑等核心组件进行单元测试。

集成测试 (Integration Tests): 模拟真实 HTTP 请求，验证 Mock Server 作为 http.Handler 或 Gin 中间件时的端到端行为。

配置驱动测试: 使用示例 mocks.json 配置，确保 Mock Server 能够正确加载和应用这些规则。

3. 测试用例说明与要求
Cursor 在编写测试代码时，应遵循 Go 语言的测试规范 (testing 包)，并使用 net/http/httptest 进行 HTTP 模拟测试。

3.1 单元测试要求 (针对 internal/mockserver/rule.go 等)
焦点: 匹配逻辑的精确性。

要求 Cursor 生成以下类型的单元测试:
路径匹配:

精确匹配: /users/1 匹配 /users/1。

路径参数匹配: 考虑 /users/:id 如何匹配 /users/123（如果实现支持）。

前缀匹配: /api/* 匹配 /api/users/ 或 /api/products。

不匹配: /users/1 不匹配 /products/1。

方法匹配: GET 请求匹配 GET 规则，POST 请求不匹配 GET 规则。

查询参数匹配:

?name=john 匹配 name=john。

?name=john&age=30 匹配 name=john 和 age=30。

缺少必要查询参数时不匹配。

多余查询参数不影响匹配（除非特别要求）。

请求头匹配:

Authorization: Bearer xyz 匹配 Authorization: Bearer xyz。

缺少或值不符时不匹配。

请求体匹配 (JSON):

当规则定义 {"key": "value"} 时，请求体 {"key": "value", "another": "data"} 应该匹配。

当规则定义 {"key": "value"} 时，请求体 {"key": "different"} 不应该匹配。

请求体结构不一致时不匹配。

空请求体匹配无 body_pattern 的规则。

3.2 集成测试要求 (针对 internal/mockserver/server.go Handler() 方法)
焦点: Mock Server 作为 HTTP 服务（或 Gin 中间件）的端到端行为。

要求 Cursor 生成以下类型的集成测试:

基本 GET 请求匹配:

测试场景: 定义一个简单的 GET 规则，验证请求该路径时返回预期的状态码和响应体。

示例规则: {"method": "GET", "path": "/test/get", "status_code": 200, "response_body": {"message": "Hello GET"}}

测试步骤: 发送 GET /test/get 请求，断言状态码 200，响应体为 {"message": "Hello GET"}。

POST 请求与 JSON 体匹配:

测试场景: 定义一个 POST 规则，要求匹配特定的 JSON 请求体字段，并返回预期的状态码和响应。

示例规则: {"method": "POST", "path": "/test/post", "body_pattern": {"name": "TestUser"}, "status_code": 201, "response_body": {"id": 123}}

测试步骤: 发送 POST /test/post 请求，带 {"name": "TestUser", "age": 30} 体，断言状态码 201，响应体为 {"id": 123}。

负面测试: 发送 POST /test/post 请求，带 {"name": "OtherUser"} 体，断言无匹配（通常返回 404 或默认）。

查询参数匹配:

测试场景: 定义一个带查询参数的 GET 规则。

示例规则: {"method": "GET", "path": "/test/query", "query_params": {"status": "active"}, "status_code": 200, "response_body": "Active Status"}

测试步骤: 发送 GET /test/query?status=active 请求，断言正确响应。

负面测试: 发送 GET /test/query?status=inactive 或 /test/query，断言无匹配。

请求头匹配:

测试场景: 定义一个带请求头的 GET 规则。

示例规则: {"method": "GET", "path": "/test/header", "headers": {"X-Custom-Header": "value"}, "status_code": 200}

测试步骤: 发送带 X-Custom-Header: value 的 GET /test/header 请求，断言正确响应。

多规则优先级:

测试场景: 定义两条可能冲突的规则（例如，一条通用路径规则，一条更具体的路径规则），验证 Mock Server 匹配到最具体的规则。

要求: Cursor 确保匹配逻辑按规则的添加顺序或某种内部优先级（例如，更精确的路径优先）进行。

无匹配规则时的行为:

测试场景: 请求一个 Mock Server 中没有定义的路径或不匹配任何规则的请求。

预期: 默认行为应该是返回 HTTP 404 Not Found 或将请求传递给 Gin 的下一个 Handler（如果作为中间件使用）。

响应头与状态码:

测试场景: 验证自定义响应头和非 200 状态码的正确返回。

示例规则: {"method": "GET", "path": "/test/error", "status_code": 403, "response_headers": {"X-Error-Code": "AUTH_FAILED"}}

测试步骤: 发送 GET /test/error，断言状态码 403，并验证响应头 X-Error-Code 的值。

延迟响应:

测试场景: 验证 delay 配置是否生效。

示例规则: {"method": "GET", "path": "/test/delay", "status_code": 200, "delay": "2s"}

测试步骤: 发送请求并测量响应时间，断言响应时间至少包含 2 秒延迟。

配置文件加载:

测试场景: 验证 AddRulesFromConfigPath 方法能够正确从 mocks.json 文件加载规则。

测试步骤: 启动 Mock Server，通过加载的规则请求一个路径，验证其行为。

4. 测试报告要求
Cursor 在完成测试后，应提供一个简洁的测试结果总结，包含：

测试执行概览: 运行了多少个测试，多少通过，多少失败。

失败测试详情: 如果有失败，请列出失败的测试用例名称和失败原因（例如，断言失败的实际值和期望值）。

代码覆盖率 (可选但推荐): 如果可以，提供对核心 Mock Server 逻辑的代码覆盖率报告。

请 Cursor 根据以上测试文档，生成相应的 Go 测试代码 (_test.go 文件) 和测试报告。
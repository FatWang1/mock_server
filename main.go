package main

import (
	"context"
	"log"
	"os"
	"os/signal"
	"syscall"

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

	// 添加一些程序化的规则示例
	ms.AddRule(&mockserver.Rule{
		Method:     "GET",
		Path:       "/health",
		StatusCode: 200,
		ResponseBody: map[string]interface{}{
			"status":  "healthy",
			"message": "Mock Server is running",
		},
	})

	// 设置优雅关闭
	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	// 监听系统信号
	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	// 启动服务器
	go func() {
		log.Println("Mock Server 正在监听 :8080...")
		if err := ms.StartWithContext(ctx, ":8080"); err != nil {
			log.Printf("服务器错误: %v", err)
		}
	}()

	// 等待关闭信号
	<-sigChan
	log.Println("收到关闭信号，正在关闭服务器...")
	cancel()
}

package main

import (
	"fmt"
	"log"
	"time"

	"github.com/q15004040209-creator/consul-wrap"
)

func main() {
	fmt.Println("=== Consul Wrap Demo ===")
	fmt.Println("服务发现与配置管理示例")

	// 初始化 Consul 客户端
	client, err := consulwrap.NewClient(&consulwrap.Config{
		Address: "localhost:8500",
		Timeout: 10 * time.Second,
	})
	if err != nil {
		log.Fatalf("创建客户端失败：%v", err)
	}

	fmt.Println("\n1. 注册服务...")

	// 注册 Web 服务
	webService := &consulwrap.ServiceRegistration{
		Name:    "web-service",
		ID:      "web-service-1",
		Port:    8080,
		Address: "192.168.1.100",
		Tags:    []string{"primary", "v1"},
		Meta:    map[string]string{"version": "1.0.0", "environment": "production"},
		Check: &consulwrap.HealthCheck{
			HTTP:     "http://192.168.1.100:8080/health",
			Interval: "10s",
			Timeout:  "5s",
		},
	}

	if err := client.RegisterService(webService); err != nil {
		log.Printf("警告：服务注册失败（可能是演示环境）：%v", err)
	} else {
		fmt.Println("✓ Web 服务注册成功")
	}

	// 注册 API 服务
	apiService := &consulwrap.ServiceRegistration{
		Name:    "api-gateway",
		ID:      "api-gateway-001",
		Port:    3000,
		Address: "10.0.0.50",
		Tags:    []string{"api", "production"},
		Meta:    map[string]string{"version": "2.0.0"},
		Check: &consulwrap.HealthCheck{
			HTTP:     "http://10.0.0.50:3000/health",
			Interval: "10s",
			Timeout:  "5s",
		},
	}

	if err := client.RegisterService(apiService); err != nil {
		log.Printf("警告：服务注册失败（可能是演示环境）：%v", err)
	} else {
		fmt.Println("✓ API 网关服务注册成功")
	}

	fmt.Println("\n2. 服务发现...")

	// 发现 Web 服务
	services, err := client.DiscoverServices("web-service")
	if err != nil {
		log.Printf("警告：服务发现失败：%v", err)
	} else {
		fmt.Printf("发现 %d 个 Web 服务实例:\n", len(services))
		for _, svc := range services {
			fmt.Printf("  - %s (%s:%d) [%v]\n", svc.ID, svc.Address, svc.Port, svc.Tags)
		}
	}

	// 发现 API 服务
	apiServices, err := client.DiscoverServices("api-gateway")
	if err != nil {
		log.Printf("警告：API 服务发现失败：%v", err)
	} else {
		fmt.Printf("发现 %d 个 API 网关实例:\n", len(apiServices))
		for _, svc := range apiServices {
			fmt.Printf("  - %s (%s:%d) [%v]\n", svc.ID, svc.Address, svc.Port, svc.Tags)
		}
	}

	fmt.Println("\n3. KV 存储操作...")

	// 存储配置
	configs := map[string]string{
		"config/database/host":     "localhost:5432",
		"config/database/user":     "admin",
		"config/cache/timeout":     "30s",
		"config/feature/flag_new":  "true",
	}

	for key, value := range configs {
		if err := client.PutKV(key, value); err != nil {
			log.Printf("警告：存储配置失败 %s: %v", key, err)
		} else {
			fmt.Printf("✓ 存储配置：%s = %s\n", key, value)
		}
	}

	fmt.Println("\n4. 读取配置...")

	// 读取配置
	dbHost, err := client.GetKV("config/database/host")
	if err != nil {
		log.Printf("警告：读取配置失败：%v", err)
	} else {
		fmt.Printf("数据库主机：%s\n", dbHost)
	}

	cacheTimeout, err := client.GetKV("config/cache/timeout")
	if err != nil {
		log.Printf("警告：读取配置失败：%v", err)
	} else {
		fmt.Printf("缓存超时：%s\n", cacheTimeout)
	}

	fmt.Println("\n5. 列出配置键...")

	// 列出配置
	keys, err := client.ListKV("config/")
	if err != nil {
		log.Printf("警告：列出配置失败：%v", err)
	} else {
		fmt.Printf("配置键列表:\n")
		for _, key := range keys {
			fmt.Printf("  - %s\n", key)
		}
	}

	fmt.Println("\n6. 健康检查...")

	// 检查服务状态
	webStatus, err := client.ServiceStatus("web-service")
	if err != nil {
		log.Printf("警告：检查服务状态失败：%v", err)
	} else {
		fmt.Printf("Web 服务状态 - 健康：%d, 警告：%d, 异常：%d\n",
			webStatus.Passing, webStatus.Warning, webStatus.Critical)
	}

	apiStatus, err := client.ServiceStatus("api-gateway")
	if err != nil {
		log.Printf("警告：检查服务状态失败：%v", err)
	} else {
		fmt.Printf("API 网关状态 - 健康：%d, 警告：%d, 异常：%d\n",
			apiStatus.Passing, apiStatus.Warning, apiStatus.Critical)
	}

	fmt.Println("\n7. 获取健康实例...")

	// 获取健康实例
	healthy, err := client.HealthyInstances("web-service")
	if err != nil {
		log.Printf("警告：获取健康实例失败：%v", err)
	} else {
		fmt.Printf("健康实例数：%d\n", len(healthy))
		if len(healthy) > 0 {
			instance := client.SelectRandomInstance(healthy)
			fmt.Printf("选中实例：%s:%d\n", instance.Address, instance.Port)
		}
	}

	fmt.Println("\n=== Demo 完成 ===")
	fmt.Println("提示：这是一个演示程序，实际运行需要 Consul 服务器")
	fmt.Println("访问 https://developer.hashicorp.com/consul 了解如何部署 Consul")
}
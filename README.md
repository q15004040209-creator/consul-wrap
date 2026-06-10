# Consul Wrap

**Consul 服务网格封装 - Go 服务发现配置工具**

[![License: BUSL-1.1](https://img.shields.io/badge/License-BUSL--1.1-yellow.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/go.dev/package/github.com/q15004040209-creator/consul-wrap.svg)](https://pkg.go.dev/github.com/q15004040209-creator/consul-wrap)
[![Go Report Card](https://goreportcard.com/badge/github.com/q15004040209-creator/consul-wrap)](https://goreportcard.com/report/github.com/q15004040209-creator/consul-wrap)

一个对 HashiCorp Consul 的轻量级 Go 封装，提供服务发现、健康检查和动态配置管理能力。

## ✨ 特性

- **服务发现** - 支持 HTTP 和 DNS 方式的服务注册与发现
- **健康检查** - 自动健康检查，故障转移和负载均衡
- **多数据中心** - 原生支持多数据中心架构
- **服务网格** - 支持 Consul Service Mesh 和透明代理
- **KV 存储** - 动态配置存储和键值对管理
- **简单易用** - 简洁的 Go API，开箱即用

## 🚀 快速开始

### 安装

```bash
go get github.com/q15004040209-creator/consul-wrap
```

### 基础示例

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/q15004040209-creator/consul-wrap"
)

func main() {
    // 初始化 Consul 客户端
    client, err := consulwrap.NewClient(&consulwrap.Config{
        Address: "localhost:8500",
        Token:   "", // 可选的 ACL Token
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // 注册服务
    service := &consulwrap.ServiceRegistration{
        Name:      "web-service",
        ID:        "web-service-1",
        Port:      8080,
        Address:   "192.168.1.100",
        Tags:      []string{"primary", "v1"},
        Meta:      map[string]string{"version": "1.0.0"},
    }
    
    if err := client.RegisterService(service); err != nil {
        log.Fatal(err)
    }
    
    fmt.Println("服务注册成功！")
    
    // 服务发现
    services, err := client.DiscoverServices("web-service")
    if err != nil {
        log.Fatal(err)
    }
    
    for _, svc := range services {
        fmt.Printf("发现服务：%s - %s:%d\n", svc.Name, svc.Address, svc.Port)
    }
}
```

## 📖 使用指南

### 1. 服务注册

```go
// 注册一个 HTTP 服务
service := &consulwrap.ServiceRegistration{
    Name:    "api-gateway",
    ID:      "api-gateway-001",
    Port:    3000,
    Address: "10.0.0.50",
    Tags:    []string{"api", "production"},
    Check: &consulwrap.HealthCheck{
        HTTP:     "http://10.0.0.50:3000/health",
        Interval: "10s",
        Timeout:  "5s",
    },
}

err := client.RegisterService(service)
```

### 2. 服务发现

```go
// 通过服务名发现所有健康实例
instances, err := client.DiscoverServices("api-gateway")
if err != nil {
    log.Fatal(err)
}

// 随机选择一个实例
instance := client.SelectRandomInstance(instances)
fmt.Printf("选中实例：%s:%d\n", instance.Address, instance.Port)
```

### 3. KV 存储操作

```go
// 存储配置
err := client.PutKV("config/database/host", "localhost:5432")

// 读取配置
value, err := client.GetKV("config/database/host")

// 删除配置
err := client.DeleteKV("config/database/host")

// 列出所有配置
keys, err := client.ListKV("config/")
```

### 4. 健康检查

```go
// 获取健康的服务实例
healthy, err := client.HealthyInstances("api-gateway")

// 检查特定服务状态
status, err := client.ServiceStatus("api-gateway")
```

## 🔧 API 参考

### Client 接口

```go
type Client interface {
    // 服务注册与发现
    RegisterService(service *ServiceRegistration) error
    DeregisterService(serviceID string) error
    DiscoverServices(serviceName string) ([]*ServiceInstance, error)
    HealthyInstances(serviceName string) ([]*ServiceInstance, error)
    
    // KV 存储
    PutKV(key string, value string) error
    GetKV(key string) (string, error)
    DeleteKV(key string) error
    ListKV(prefix string) ([]string, error)
    
    // 健康检查
    ServiceStatus(serviceName string) (*ServiceStatus, error)
}
```

## 📋 配置选项

```go
type Config struct {
    Address   string // Consul 地址，默认 "localhost:8500"
    Token     string // ACL Token (可选)
    Datacenter string // 数据中心名称 (可选)
    Timeout   time.Duration // 请求超时 (可选)
}
```

## 🔗 相关资源

- [Consul 官方文档](https://developer.hashicorp.com/consul/docs)
- [Consul GitHub 仓库](https://github.com/hashicorp/consul)
- [Go 包参考](https://pkg.go.dev/github.com/q15004040209-creator/consul-wrap)

## 🤝 贡献

欢迎提交 Issue 和 Pull Request！

## 📄 许可证

采用 BUSL-1.1 许可证。详细信息请参阅 [LICENSE](LICENSE) 文件。

---

**Consul Wrap** - 让服务发现更简单

---

# Consul Wrap - English Version

**Consul Service Mesh Wrapper - Go Service Discovery & Configuration Tool**

[![License: BUSL-1.1](https://img.shields.io/badge/License-BUSL--1.1-yellow.svg)](LICENSE)
[![Go Reference](https://pkg.go.dev/badge/go.dev/package/github.com/q15004040209-creator/consul-wrap.svg)](https://pkg.go.dev/github.com/q15004040209-creator/consul-wrap)
[![Go Report Card](https://goreportcard.com/badge/github.com/q15004040209-creator/consul-wrap)](https://goreportcard.com/report/github.com/q15004040209-creator/consul-wrap)

A lightweight Go wrapper for HashiCorp Consul, providing service discovery, health checking, and dynamic configuration management.

## ✨ Features

- **Service Discovery** - Service registration and discovery via HTTP or DNS
- **Health Checking** - Automatic health checks with failover and load balancing
- **Multi-Datacenter** - Native multi-datacenter architecture support
- **Service Mesh** - Consul Service Mesh and transparent proxy support
- **KV Store** - Dynamic configuration storage and key-value management
- **Simple API** - Clean Go interface, ready to use out of the box

## 🚀 Quick Start

### Installation

```bash
go get github.com/q15004040209-creator/consul-wrap
```

### Basic Example

```go
package main

import (
    "fmt"
    "log"
    
    "github.com/q15004040209-creator/consul-wrap"
)

func main() {
    // Initialize Consul client
    client, err := consulwrap.NewClient(&consulwrap.Config{
        Address: "localhost:8500",
        Token:   "", // Optional ACL Token
    })
    if err != nil {
        log.Fatal(err)
    }
    
    // Register service
    service := &consulwrap.ServiceRegistration{
        Name:      "web-service",
        ID:        "web-service-1",
        Port:      8080,
        Address:   "192.168.1.100",
        Tags:      []string{"primary", "v1"},
        Meta:      map[string]string{"version": "1.0.0"},
    }
    
    if err := client.RegisterService(service); err != nil {
        log.Fatal(err)
    }
    
    fmt.Println("Service registered successfully!")
    
    // Service discovery
    services, err := client.DiscoverServices("web-service")
    if err != nil {
        log.Fatal(err)
    }
    
    for _, svc := range services {
        fmt.Printf("Discovered service: %s - %s:%d\n", svc.Name, svc.Address, svc.Port)
    }
}
```

## 📖 Usage Guide

### 1. Service Registration

```go
// Register an HTTP service
service := &consulwrap.ServiceRegistration{
    Name:    "api-gateway",
    ID:      "api-gateway-001",
    Port:    3000,
    Address: "10.0.0.50",
    Tags:    []string{"api", "production"},
    Check: &consulwrap.HealthCheck{
        HTTP:     "http://10.0.0.50:3000/health",
        Interval: "10s",
        Timeout:  "5s",
    },
}

err := client.RegisterService(service)
```

### 2. Service Discovery

```go
// Discover all healthy instances by service name
instances, err := client.DiscoverServices("api-gateway")
if err != nil {
    log.Fatal(err)
}

// Select a random instance
instance := client.SelectRandomInstance(instances)
fmt.Printf("Selected instance: %s:%d\n", instance.Address, instance.Port)
```

### 3. KV Store Operations

```go
// Store configuration
err := client.PutKV("config/database/host", "localhost:5432")

// Read configuration
value, err := client.GetKV("config/database/host")

// Delete configuration
err := client.DeleteKV("config/database/host")

// List all configurations
keys, err := client.ListKV("config/")
```

### 4. Health Checking

```go
// Get healthy service instances
healthy, err := client.HealthyInstances("api-gateway")

// Check specific service status
status, err := client.ServiceStatus("api-gateway")
```

## 🔧 API Reference

### Client Interface

```go
type Client interface {
    // Service registration and discovery
    RegisterService(service *ServiceRegistration) error
    DeregisterService(serviceID string) error
    DiscoverServices(serviceName string) ([]*ServiceInstance, error)
    HealthyInstances(serviceName string) ([]*ServiceInstance, error)
    
    // KV Store
    PutKV(key string, value string) error
    GetKV(key string) (string, error)
    DeleteKV(key string) error
    ListKV(prefix string) ([]string, error)
    
    // Health checking
    ServiceStatus(serviceName string) (*ServiceStatus, error)
}
```

## 📋 Configuration Options

```go
type Config struct {
    Address   string        // Consul address, default "localhost:8500"
    Token     string        // ACL Token (optional)
    Datacenter string       // Datacenter name (optional)
    Timeout   time.Duration // Request timeout (optional)
}
```

## 🔗 Resources

- [Official Consul Documentation](https://developer.hashicorp.com/consul/docs)
- [Consul GitHub Repository](https://github.com/hashicorp/consul)
- [Go Package Reference](https://pkg.go.dev/github.com/q15004040209-creator/consul-wrap)

## 🤝 Contributing

Issues and Pull Requests are welcome!

## 📄 License

Licensed under BUSL-1.1. See the [LICENSE](LICENSE) file for details.

---

**Consul Wrap** - Making Service Discovery Simple
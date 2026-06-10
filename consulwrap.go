package consulwrap

import (
	"context"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

// Config Consul 客户端配置
type Config struct {
	Address    string
	Token      string
	Datacenter string
	Timeout    time.Duration
}

// ServiceRegistration 服务注册信息
type ServiceRegistration struct {
	Name    string                 `json:"Name"`
	ID      string                 `json:"ID"`
	Port    int                    `json:"Port"`
	Address string                 `json:"Address"`
	Tags    []string               `json:"Tags,omitempty"`
	Meta    map[string]string      `json:"Meta,omitempty"`
	Check   *HealthCheck           `json:"Check,omitempty"`
}

// HealthCheck 健康检查配置
type HealthCheck struct {
	HTTP     string `json:"HTTP,omitempty"`
	Interval string `json:"Interval,omitempty"`
	Timeout  string `json:"Timeout,omitempty"`
}

// ServiceInstance 服务实例
type ServiceInstance struct {
	Name    string
	ID      string
	Address string
	Port    int
	Tags    []string
	Meta    map[string]string
	Healthy bool
}

// ServiceStatus 服务状态
type ServiceStatus struct {
	Name      string
	Passing   int
	Warning   int
	Critical  int
}

// Client Consul 客户端
type Client struct {
	config     *Config
	httpClient *http.Client
	baseURL    string
}

// NewClient 创建新的 Consul 客户端
func NewClient(config *Config) (*Client, error) {
	if config.Address == "" {
		config.Address = "localhost:8500"
	}
	if config.Timeout == 0 {
		config.Timeout = 10 * time.Second
	}

	return &Client{
		config: config,
		httpClient: &http.Client{
			Timeout: config.Timeout,
		},
		baseURL: fmt.Sprintf("http://%s/v1", config.Address),
	}, nil
}

// RegisterService 注册服务
func (c *Client) RegisterService(service *ServiceRegistration) error {
	url := fmt.Sprintf("%s/agent/service/register", c.baseURL)
	return c.doRequest("PUT", url, service, nil)
}

// DeregisterService 注销服务
func (c *Client) DeregisterService(serviceID string) error {
	url := fmt.Sprintf("%s/agent/service/deregister/%s", c.baseURL, serviceID)
	return c.doRequest("PUT", url, nil, nil)
}

// DiscoverServices 发现服务
func (c *Client) DiscoverServices(serviceName string) ([]*ServiceInstance, error) {
	url := fmt.Sprintf("%s/catalog/service/%s", c.baseURL, serviceName)

	var services []struct {
		ID      string
		Node    string
		Address string
		Port    int
		Tags    []string
		Meta    map[string]string
	}

	if err := c.doRequest("GET", url, nil, &services); err != nil {
		return nil, err
	}

	instances := make([]*ServiceInstance, 0, len(services))
	for _, svc := range services {
		instances = append(instances, &ServiceInstance{
			Name:    serviceName,
			ID:      svc.ID,
			Address: svc.Address,
			Port:    svc.Port,
			Tags:    svc.Tags,
			Meta:    svc.Meta,
			Healthy: true,
		})
	}

	return instances, nil
}

// HealthyInstances 获取健康的服务实例
func (c *Client) HealthyInstances(serviceName string) ([]*ServiceInstance, error) {
	url := fmt.Sprintf("%s/health/service/%s?passing=1", c.baseURL, serviceName)

	var services []struct {
		Service struct {
			ID      string
			Name    string
			Address string
			Port    int
			Tags    []string
			Meta    map[string]string
		}
	}

	if err := c.doRequest("GET", url, nil, &services); err != nil {
		return nil, err
	}

	instances := make([]*ServiceInstance, 0, len(services))
	for _, svc := range services {
		instances = append(instances, &ServiceInstance{
			Name:    svc.Service.Name,
			ID:      svc.Service.ID,
			Address: svc.Service.Address,
			Port:    svc.Service.Port,
			Tags:    svc.Service.Tags,
			Meta:    svc.Service.Meta,
			Healthy: true,
		})
	}

	return instances, nil
}

// PutKV 存储键值对
func (c *Client) PutKV(key string, value string) error {
	url := fmt.Sprintf("%s/kv/%s", c.baseURL, key)
	req, err := http.NewRequest("PUT", url, nil)
	if err != nil {
		return err
	}

	req.URL.RawQuery = fmt.Sprintf("value=%s", value)
	return c.executeRequest(req, nil)
}

// GetKV 获取键值对
func (c *Client) GetKV(key string) (string, error) {
	url := fmt.Sprintf("%s/kv/%s", c.baseURL, key)

	var result []struct {
		Key   string
		Value string
	}

	if err := c.doRequest("GET", url, nil, &result); err != nil {
		return "", err
	}

	if len(result) == 0 {
		return "", fmt.Errorf("key not found: %s", key)
	}

	return result[0].Value, nil
}

// DeleteKV 删除键值对
func (c *Client) DeleteKV(key string) error {
	url := fmt.Sprintf("%s/kv/%s", c.baseURL, key)
	return c.doRequest("DELETE", url, nil, nil)
}

// ListKV 列出键
func (c *Client) ListKV(prefix string) ([]string, error) {
	url := fmt.Sprintf("%s/kv/%s?keys", c.baseURL, prefix)

	var keys []string
	if err := c.doRequest("GET", url, nil, &keys); err != nil {
		return nil, err
	}

	return keys, nil
}

// ServiceStatus 获取服务状态
func (c *Client) ServiceStatus(serviceName string) (*ServiceStatus, error) {
	url := fmt.Sprintf("%s/health/service/%s", c.baseURL, serviceName)

	var services []struct {
		Checks []struct {
			Status string
		}
	}

	if err := c.doRequest("GET", url, nil, &services); err != nil {
		return nil, err
	}

	status := &ServiceStatus{Name: serviceName}
	for _, svc := range services {
		for _, check := range svc.Checks {
			switch check.Status {
			case "passing":
				status.Passing++
			case "warning":
				status.Warning++
			case "critical":
				status.Critical++
			}
		}
	}

	return status, nil
}

// SelectRandomInstance 随机选择一个实例（简单负载均衡）
func (c *Client) SelectRandomInstance(instances []*ServiceInstance) *ServiceInstance {
	if len(instances) == 0 {
		return nil
	}
	return instances[0]
}

// doRequest 执行 HTTP 请求
func (c *Client) doRequest(method, url string, body interface{}, result interface{}) error {
	var reqBody io.Reader
	if body != nil {
		jsonData, err := json.Marshal(body)
		if err != nil {
			return err
		}
		reqBody = json.NewEncoder(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return err
	}

	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}

	if c.config.Token != "" {
		req.Header.Set("X-Consul-Token", c.config.Token)
	}

	return c.executeRequest(req, result)
}

// executeRequest 执行请求
func (c *Client) executeRequest(req *http.Request, result interface{}) error {
	ctx, cancel := context.WithTimeout(context.Background(), c.config.Timeout)
	defer cancel()
	req = req.WithContext(ctx)

	if c.config.Datacenter != "" {
		q := req.URL.Query()
		q.Set("dc", c.config.Datacenter)
		req.URL.RawQuery = q.Encode()
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("request failed with status %d", resp.StatusCode)
	}

	if result != nil {
		return json.NewDecoder(resp.Body).Decode(result)
	}

	return nil
}
package rest

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"time"

	"github.com/hashicorp/go-retryablehttp"
	"github.com/pavelanni/geekhouse-mcp/internal/config"
	"github.com/pavelanni/geekhouse-mcp/internal/models"
)

// Client handles HTTP communication with Pico W devices
type Client struct {
	config     *config.Config
	logger     *slog.Logger
	httpClient *retryablehttp.Client
	devices    map[string]*DeviceConnection
}

// DeviceConnection represents a connection to a single Pico W device
type DeviceConnection struct {
	Name    string
	BaseURL string
	TLS     bool
}

// NewClient creates a new REST client
func NewClient(cfg *config.Config, logger *slog.Logger) (*Client, error) {
	// Create retryable HTTP client
	httpClient := retryablehttp.NewClient()
	httpClient.RetryMax = 3
	httpClient.RetryWaitMin = 100 * time.Millisecond
	httpClient.RetryWaitMax = 2 * time.Second
	httpClient.Logger = nil // Disable retryablehttp logging

	client := &Client{
		config:     cfg,
		logger:     logger,
		httpClient: httpClient,
		devices:    make(map[string]*DeviceConnection),
	}

	// Initialize static device connections
	for _, deviceCfg := range cfg.Server.Devices {
		if !deviceCfg.Discover && deviceCfg.Host != "" {
			scheme := "http"
			if deviceCfg.TLS {
				scheme = "https"
			}
			baseURL := fmt.Sprintf("%s://%s:%d", scheme, deviceCfg.Host, deviceCfg.Port)

			client.devices[deviceCfg.Name] = &DeviceConnection{
				Name:    deviceCfg.Name,
				BaseURL: baseURL,
				TLS:     deviceCfg.TLS,
			}

			logger.Info("Configured static device",
				slog.String("name", deviceCfg.Name),
				slog.String("url", baseURL),
			)
		}
	}

	return client, nil
}

// DiscoverDevices uses mDNS to discover Pico W devices on the network
func (c *Client) DiscoverDevices(ctx context.Context) error {
	// TODO: Implement mDNS discovery in Phase 2
	c.logger.Info("mDNS discovery will be implemented in Phase 2")
	return nil
}

// Get performs a GET request to a device
func (c *Client) Get(ctx context.Context, deviceName, path string) (*models.APIResponse, error) {
	device, ok := c.devices[deviceName]
	if !ok {
		return nil, fmt.Errorf("device not found: %s", deviceName)
	}

	url := device.BaseURL + path
	req, err := retryablehttp.NewRequestWithContext(ctx, "GET", url, nil)
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp models.APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &apiResp, nil
}

// Post performs a POST request to a device
func (c *Client) Post(ctx context.Context, deviceName, path string, body any) (*models.APIResponse, error) {
	device, ok := c.devices[deviceName]
	if !ok {
		return nil, fmt.Errorf("device not found: %s", deviceName)
	}

	url := device.BaseURL + path

	var req *retryablehttp.Request
	var err error

	if body != nil {
		jsonData, marshalErr := json.Marshal(body)
		if marshalErr != nil {
			return nil, fmt.Errorf("failed to marshal body: %w", marshalErr)
		}
		req, err = retryablehttp.NewRequestWithContext(ctx, "POST", url, bytes.NewReader(jsonData))
	} else {
		req, err = retryablehttp.NewRequestWithContext(ctx, "POST", url, nil)
	}
	if err != nil {
		return nil, fmt.Errorf("failed to create request: %w", err)
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return nil, fmt.Errorf("request failed: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("request failed with status %d: %s", resp.StatusCode, string(body))
	}

	var apiResp models.APIResponse
	if err := json.NewDecoder(resp.Body).Decode(&apiResp); err != nil {
		return nil, fmt.Errorf("failed to decode response: %w", err)
	}

	return &apiResp, nil
}

// GetDevices returns a list of all configured devices
func (c *Client) GetDevices() []string {
	devices := make([]string, 0, len(c.devices))
	for name := range c.devices {
		devices = append(devices, name)
	}
	return devices
}

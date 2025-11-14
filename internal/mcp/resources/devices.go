package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"strings"
	"sync"
	"time"

	"github.com/pavelanni/geekhouse-mcp/internal/rest"
)

// DeviceResource provides state for individual devices
// URI pattern: device://{type}/{id}
// Examples: device://led/1, device://sensor/4, device://motor/1
//
// This resource supports caching with TTL to avoid hammering the Pico W
type DeviceResource struct {
	client *rest.Client
	logger *slog.Logger

	// Cache for device state
	cache      map[string]*cachedDevice
	cacheMutex sync.RWMutex

	// TTL for different device types
	ledTTL    time.Duration
	sensorTTL time.Duration
	motorTTL  time.Duration
}

// cachedDevice stores device state with expiration
type cachedDevice struct {
	data      map[string]any
	expiresAt time.Time
}

// NewDeviceResource creates a new device resource provider
func NewDeviceResource(client *rest.Client, logger *slog.Logger) *DeviceResource {
	return &DeviceResource{
		client:    client,
		logger:    logger,
		cache:     make(map[string]*cachedDevice),
		ledTTL:    30 * time.Second,  // LEDs change less frequently
		sensorTTL: 5 * time.Second,   // Sensors need fresher data
		motorTTL:  10 * time.Second,  // Motors intermediate
	}
}

// ParseURI extracts device type and ID from a resource URI
// Example: "device://sensor/4" → type="sensor", id="4"
func (r *DeviceResource) ParseURI(uri string) (deviceType, deviceID string, err error) {
	// Expected format: device://TYPE/ID
	if !strings.HasPrefix(uri, "device://") {
		return "", "", fmt.Errorf("invalid device URI: %s", uri)
	}

	parts := strings.Split(strings.TrimPrefix(uri, "device://"), "/")
	if len(parts) != 2 {
		return "", "", fmt.Errorf("invalid device URI format: %s (expected device://type/id)", uri)
	}

	return parts[0], parts[1], nil
}

// Read fetches the current state of a device
// Uses caching to avoid excessive API calls
func (r *DeviceResource) Read(ctx context.Context, deviceName, uri string) (string, error) {
	deviceType, deviceID, err := r.ParseURI(uri)
	if err != nil {
		return "", err
	}

	r.logger.Info("Reading device resource",
		slog.String("uri", uri),
		slog.String("device", deviceName),
		slog.String("type", deviceType),
		slog.String("id", deviceID),
	)

	// Check cache first
	cacheKey := fmt.Sprintf("%s:%s", deviceName, uri)
	r.cacheMutex.RLock()
	cached, exists := r.cache[cacheKey]
	r.cacheMutex.RUnlock()

	// Return cached data if still valid
	if exists && time.Now().Before(cached.expiresAt) {
		r.logger.Debug("Returning cached device state",
			slog.String("uri", uri),
			slog.Duration("ttl_remaining", time.Until(cached.expiresAt)),
		)
		data, _ := json.MarshalIndent(cached.data, "", "  ")
		return string(data), nil
	}

	// Cache miss or expired - fetch from API
	endpoint := r.buildEndpoint(deviceType, deviceID)

	resp, err := r.client.Get(ctx, deviceName, endpoint)
	if err != nil {
		r.logger.Error("Failed to fetch device state",
			slog.String("device", deviceName),
			slog.String("endpoint", endpoint),
			slog.Any("error", err),
		)
		return "", fmt.Errorf("failed to fetch device state: %w", err)
	}

	// Convert response to generic map for caching
	result := make(map[string]any)
	if resp.Data != nil {
		// If Data is already a map, use it directly
		if dataMap, ok := resp.Data.(map[string]any); ok {
			result = dataMap
		} else {
			// Otherwise, marshal and unmarshal to get a map
			bytes, _ := json.Marshal(resp)
			json.Unmarshal(bytes, &result)
		}
	}

	// Determine TTL based on device type
	ttl := r.getTTL(deviceType)

	// Cache the result
	r.cacheMutex.Lock()
	r.cache[cacheKey] = &cachedDevice{
		data:      result,
		expiresAt: time.Now().Add(ttl),
	}
	r.cacheMutex.Unlock()

	r.logger.Debug("Cached device state",
		slog.String("uri", uri),
		slog.Duration("ttl", ttl),
	)

	// Return formatted JSON
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal device state: %w", err)
	}

	return string(data), nil
}

// buildEndpoint constructs the REST API endpoint for a device
// Maps MCP URI pattern to REST endpoint
func (r *DeviceResource) buildEndpoint(deviceType, deviceID string) string {
	switch deviceType {
	case "led":
		return fmt.Sprintf("/leds/%s", deviceID)
	case "sensor":
		return fmt.Sprintf("/sensors/%s", deviceID)
	case "motor":
		return fmt.Sprintf("/motors/%s", deviceID)
	default:
		return fmt.Sprintf("/%ss/%s", deviceType, deviceID) // fallback
	}
}

// getTTL returns the cache TTL for a device type
func (r *DeviceResource) getTTL(deviceType string) time.Duration {
	switch deviceType {
	case "led":
		return r.ledTTL
	case "sensor":
		return r.sensorTTL
	case "motor":
		return r.motorTTL
	default:
		return 10 * time.Second
	}
}

// Description returns a description for a specific device resource
func (r *DeviceResource) Description(uri string) string {
	deviceType, deviceID, err := r.ParseURI(uri)
	if err != nil {
		return "Device state"
	}
	return fmt.Sprintf("Current state of %s %s", deviceType, deviceID)
}

// MimeType returns the MIME type for device resources
func (r *DeviceResource) MimeType() string {
	return "application/json"
}

// InvalidateCache clears cached data for a specific device
// Called after tool actions that modify device state
func (r *DeviceResource) InvalidateCache(deviceName, deviceType, deviceID string) {
	uri := fmt.Sprintf("device://%s/%s", deviceType, deviceID)
	cacheKey := fmt.Sprintf("%s:%s", deviceName, uri)

	r.cacheMutex.Lock()
	delete(r.cache, cacheKey)
	r.cacheMutex.Unlock()

	r.logger.Debug("Invalidated cache",
		slog.String("cache_key", cacheKey),
	)
}

// DeviceListResource provides a list of all devices of a specific type
// URI pattern: devices://{type}
// Examples: devices://leds, devices://sensors, devices://motors
type DeviceListResource struct {
	client *rest.Client
	logger *slog.Logger

	// Cache for device lists
	cache      map[string]*cachedDeviceList
	cacheMutex sync.RWMutex
	cacheTTL   time.Duration
}

// cachedDeviceList stores a list of devices with expiration
type cachedDeviceList struct {
	data      map[string]any
	expiresAt time.Time
}

// NewDeviceListResource creates a new device list resource provider
func NewDeviceListResource(client *rest.Client, logger *slog.Logger) *DeviceListResource {
	return &DeviceListResource{
		client:   client,
		logger:   logger,
		cache:    make(map[string]*cachedDeviceList),
		cacheTTL: 30 * time.Second, // Device lists change infrequently
	}
}

// ParseListURI extracts device type from a resource URI
// Example: "devices://sensors" → type="sensors"
func (r *DeviceListResource) ParseListURI(uri string) (deviceType string, err error) {
	if !strings.HasPrefix(uri, "devices://") {
		return "", fmt.Errorf("invalid devices URI: %s", uri)
	}

	deviceType = strings.TrimPrefix(uri, "devices://")
	if deviceType == "" {
		return "", fmt.Errorf("empty device type in URI: %s", uri)
	}

	return deviceType, nil
}

// Read fetches the list of devices of a specific type
func (r *DeviceListResource) Read(ctx context.Context, deviceName, uri string) (string, error) {
	deviceType, err := r.ParseListURI(uri)
	if err != nil {
		return "", err
	}

	r.logger.Info("Reading device list resource",
		slog.String("uri", uri),
		slog.String("device", deviceName),
		slog.String("type", deviceType),
	)

	// Check cache first
	cacheKey := fmt.Sprintf("%s:%s", deviceName, uri)
	r.cacheMutex.RLock()
	cached, exists := r.cache[cacheKey]
	r.cacheMutex.RUnlock()

	// Return cached data if still valid
	if exists && time.Now().Before(cached.expiresAt) {
		r.logger.Debug("Returning cached device list",
			slog.String("uri", uri),
			slog.Duration("ttl_remaining", time.Until(cached.expiresAt)),
		)
		data, _ := json.MarshalIndent(cached.data, "", "  ")
		return string(data), nil
	}

	// Cache miss or expired - fetch from API
	endpoint := fmt.Sprintf("/%s", deviceType)

	resp, err := r.client.Get(ctx, deviceName, endpoint)
	if err != nil {
		r.logger.Error("Failed to fetch device list",
			slog.String("device", deviceName),
			slog.String("endpoint", endpoint),
			slog.Any("error", err),
		)
		return "", fmt.Errorf("failed to fetch device list: %w", err)
	}

	// Convert response to generic map for caching
	result := make(map[string]any)
	if resp.Data != nil {
		// If Data is already a map, use it directly
		if dataMap, ok := resp.Data.(map[string]any); ok {
			result = dataMap
		} else {
			// Otherwise, marshal and unmarshal to get a map
			bytes, _ := json.Marshal(resp)
			json.Unmarshal(bytes, &result)
		}
	}

	// Cache the result
	r.cacheMutex.Lock()
	r.cache[cacheKey] = &cachedDeviceList{
		data:      result,
		expiresAt: time.Now().Add(r.cacheTTL),
	}
	r.cacheMutex.Unlock()

	r.logger.Debug("Cached device list",
		slog.String("uri", uri),
		slog.Duration("ttl", r.cacheTTL),
	)

	// Return formatted JSON
	data, err := json.MarshalIndent(result, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal device list: %w", err)
	}

	return string(data), nil
}

// Description returns a description for a device list resource
func (r *DeviceListResource) Description(uri string) string {
	deviceType, err := r.ParseListURI(uri)
	if err != nil {
		return "List of devices"
	}
	return fmt.Sprintf("List of all %s", deviceType)
}

// MimeType returns the MIME type for device list resources
func (r *DeviceListResource) MimeType() string {
	return "application/json"
}

// InvalidateCache clears cached device list
func (r *DeviceListResource) InvalidateCache(deviceName, deviceType string) {
	uri := fmt.Sprintf("devices://%s", deviceType)
	cacheKey := fmt.Sprintf("%s:%s", deviceName, uri)

	r.cacheMutex.Lock()
	delete(r.cache, cacheKey)
	r.cacheMutex.Unlock()

	r.logger.Debug("Invalidated device list cache",
		slog.String("cache_key", cacheKey),
	)
}

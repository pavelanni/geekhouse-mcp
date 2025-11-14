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

// SensorStreamResource provides real-time sensor data streams via subscriptions
// URI pattern: sensor-data://{id}/stream
// Examples: sensor-data://4/stream (temperature sensor 4)
//
// This resource supports subscriptions with configurable poll intervals
type SensorStreamResource struct {
	client *rest.Client
	logger *slog.Logger

	// Subscription management
	subscriptions map[string]*sensorSubscription
	subMutex      sync.RWMutex

	// Poll interval for subscriptions
	pollInterval time.Duration
}

// sensorSubscription tracks an active subscription to a sensor
type sensorSubscription struct {
	deviceName string
	sensorID   string
	uri        string

	// Latest sensor reading
	lastValue     float64
	lastRawValue  int
	lastTimestamp time.Time

	// Subscription control
	ctx    context.Context
	cancel context.CancelFunc

	// Notification channel
	// In a real MCP implementation, this would trigger notifications to the client
	// For now, we just log changes
	notifyChan chan SensorReading
}

// SensorReading represents a sensor reading with timestamp
type SensorReading struct {
	SensorID        string    `json:"sensor_id"`
	Type            string    `json:"type"`
	Location        string    `json:"location"`
	CalibratedValue float64   `json:"calibrated_value"`
	RawValue        int       `json:"raw_value"`
	Unit            string    `json:"unit"`
	Timestamp       time.Time `json:"timestamp"`
}

// NewSensorStreamResource creates a new sensor stream resource provider
func NewSensorStreamResource(client *rest.Client, logger *slog.Logger, pollInterval time.Duration) *SensorStreamResource {
	if pollInterval == 0 {
		pollInterval = 2 * time.Second // Default: poll every 2 seconds
	}

	return &SensorStreamResource{
		client:        client,
		logger:        logger,
		subscriptions: make(map[string]*sensorSubscription),
		pollInterval:  pollInterval,
	}
}

// ParseStreamURI extracts sensor ID from a sensor stream URI
// Example: "sensor-data://4/stream" → id="4"
func (r *SensorStreamResource) ParseStreamURI(uri string) (sensorID string, err error) {
	// Expected format: sensor-data://ID/stream
	if !strings.HasPrefix(uri, "sensor-data://") {
		return "", fmt.Errorf("invalid sensor stream URI: %s", uri)
	}

	parts := strings.Split(strings.TrimPrefix(uri, "sensor-data://"), "/")
	if len(parts) != 2 || parts[1] != "stream" {
		return "", fmt.Errorf("invalid sensor stream URI format: %s (expected sensor-data://id/stream)", uri)
	}

	return parts[0], nil
}

// Read fetches the current sensor reading
// For streams, this returns the latest value (useful for initial read before subscribing)
func (r *SensorStreamResource) Read(ctx context.Context, deviceName, uri string) (string, error) {
	sensorID, err := r.ParseStreamURI(uri)
	if err != nil {
		return "", err
	}

	r.logger.Info("Reading sensor stream resource",
		slog.String("uri", uri),
		slog.String("device", deviceName),
		slog.String("sensor_id", sensorID),
	)

	// Fetch current sensor value
	reading, err := r.fetchSensorReading(ctx, deviceName, sensorID)
	if err != nil {
		return "", err
	}

	// Format as JSON
	data, err := json.MarshalIndent(reading, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal sensor reading: %w", err)
	}

	return string(data), nil
}

// Subscribe starts a real-time subscription to sensor updates
// This is called when Claude requests to monitor a sensor
func (r *SensorStreamResource) Subscribe(ctx context.Context, deviceName, uri string) error {
	sensorID, err := r.ParseStreamURI(uri)
	if err != nil {
		return err
	}

	subKey := fmt.Sprintf("%s:%s", deviceName, uri)

	r.subMutex.Lock()
	defer r.subMutex.Unlock()

	// Check if already subscribed
	if _, exists := r.subscriptions[subKey]; exists {
		r.logger.Info("Already subscribed to sensor stream",
			slog.String("uri", uri),
			slog.String("device", deviceName),
		)
		return nil // Already subscribed, not an error
	}

	// Create subscription context
	subCtx, cancel := context.WithCancel(ctx)

	sub := &sensorSubscription{
		deviceName: deviceName,
		sensorID:   sensorID,
		uri:        uri,
		ctx:        subCtx,
		cancel:     cancel,
		notifyChan: make(chan SensorReading, 10), // Buffer for notifications
	}

	r.subscriptions[subKey] = sub

	r.logger.Info("Started sensor stream subscription",
		slog.String("uri", uri),
		slog.String("device", deviceName),
		slog.String("sensor_id", sensorID),
		slog.Duration("poll_interval", r.pollInterval),
	)

	// Start polling goroutine
	go r.pollSensor(sub)

	return nil
}

// Unsubscribe stops a sensor subscription
func (r *SensorStreamResource) Unsubscribe(deviceName, uri string) error {
	subKey := fmt.Sprintf("%s:%s", deviceName, uri)

	r.subMutex.Lock()
	defer r.subMutex.Unlock()

	sub, exists := r.subscriptions[subKey]
	if !exists {
		return fmt.Errorf("no active subscription for %s", uri)
	}

	// Cancel the subscription context (stops polling)
	sub.cancel()
	close(sub.notifyChan)
	delete(r.subscriptions, subKey)

	r.logger.Info("Stopped sensor stream subscription",
		slog.String("uri", uri),
		slog.String("device", deviceName),
	)

	return nil
}

// pollSensor continuously polls a sensor and sends notifications on changes
// This runs in a goroutine for each subscription
func (r *SensorStreamResource) pollSensor(sub *sensorSubscription) {
	ticker := time.NewTicker(r.pollInterval)
	defer ticker.Stop()

	for {
		select {
		case <-sub.ctx.Done():
			// Subscription cancelled
			return

		case <-ticker.C:
			// Poll the sensor
			reading, err := r.fetchSensorReading(sub.ctx, sub.deviceName, sub.sensorID)
			if err != nil {
				r.logger.Error("Failed to poll sensor",
					slog.String("device", sub.deviceName),
					slog.String("sensor_id", sub.sensorID),
					slog.Any("error", err),
				)
				continue
			}

			// Check if value changed
			valueChanged := (reading.CalibratedValue != sub.lastValue)
			rawChanged := (reading.RawValue != sub.lastRawValue)

			if valueChanged || rawChanged || sub.lastTimestamp.IsZero() {
				// Value changed or first reading - send notification
				sub.lastValue = reading.CalibratedValue
				sub.lastRawValue = reading.RawValue
				sub.lastTimestamp = reading.Timestamp

				r.logger.Info("Sensor value changed",
					slog.String("sensor_id", sub.sensorID),
					slog.Float64("value", reading.CalibratedValue),
					slog.String("unit", reading.Unit),
				)

				// In a real MCP implementation, this would trigger a notification
				// to the client. For now, just log and send to channel
				select {
				case sub.notifyChan <- reading:
					// Notification sent
				default:
					// Channel full, drop oldest notification
					r.logger.Warn("Notification channel full, dropping reading",
						slog.String("sensor_id", sub.sensorID),
					)
				}
			}
		}
	}
}

// fetchSensorReading gets the current sensor reading from the REST API
func (r *SensorStreamResource) fetchSensorReading(ctx context.Context, deviceName, sensorID string) (SensorReading, error) {
	endpoint := fmt.Sprintf("/sensors/%s/value", sensorID)

	resp, err := r.client.Get(ctx, deviceName, endpoint)
	if err != nil {
		return SensorReading{}, fmt.Errorf("failed to fetch sensor value: %w", err)
	}

	// Parse the response data
	var reading SensorReading
	reading.Timestamp = time.Now()

	// The response should contain sensor data
	// We need to extract the relevant fields
	if dataMap, ok := resp.Data.(map[string]interface{}); ok {
		if id, ok := dataMap["id"].(string); ok {
			reading.SensorID = id
		}
		if sensorType, ok := dataMap["type"].(string); ok {
			reading.Type = sensorType
		}
		if location, ok := dataMap["location"].(string); ok {
			reading.Location = location
		}
		if unit, ok := dataMap["unit"].(string); ok {
			reading.Unit = unit
		}
		if calibrated, ok := dataMap["calibrated_value"].(float64); ok {
			reading.CalibratedValue = calibrated
		}
		if raw, ok := dataMap["raw_value"].(float64); ok {
			reading.RawValue = int(raw)
		}
	}

	return reading, nil
}

// Description returns a description for a sensor stream resource
func (r *SensorStreamResource) Description(uri string) string {
	sensorID, err := r.ParseStreamURI(uri)
	if err != nil {
		return "Sensor data stream"
	}
	return fmt.Sprintf("Real-time data stream for sensor %s", sensorID)
}

// MimeType returns the MIME type for sensor stream resources
func (r *SensorStreamResource) MimeType() string {
	return "application/json"
}

// GetActiveSubscriptions returns the number of active subscriptions
// Useful for monitoring and debugging
func (r *SensorStreamResource) GetActiveSubscriptions() int {
	r.subMutex.RLock()
	defer r.subMutex.RUnlock()
	return len(r.subscriptions)
}

// StopAll stops all active subscriptions
// Called during server shutdown
func (r *SensorStreamResource) StopAll() {
	r.subMutex.Lock()
	defer r.subMutex.Unlock()

	for key, sub := range r.subscriptions {
		sub.cancel()
		close(sub.notifyChan)
		delete(r.subscriptions, key)
	}

	r.logger.Info("Stopped all sensor stream subscriptions")
}

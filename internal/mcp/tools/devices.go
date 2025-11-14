package tools

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pavelanni/geekhouse-mcp/internal/rest"
)

// DevicesTool handles device listing and status operations
type DevicesTool struct {
	client *rest.Client
	logger *slog.Logger
}

// NewDevicesTool creates a new devices tool
func NewDevicesTool(client *rest.Client, logger *slog.Logger) *DevicesTool {
	return &DevicesTool{
		client: client,
		logger: logger,
	}
}

// ListDevicesInput defines the input parameters for the list_devices tool
type ListDevicesInput struct {
	DeviceName     string  `json:"device_name" jsonschema:"Name of the device to query (from config)"`
	DeviceType     *string `json:"device_type,omitempty" jsonschema:"Filter by device type: led, sensor, motor, lcd"`
	FilterLocation *string `json:"filter_location,omitempty" jsonschema:"Filter by location"`
}

// DeviceInfo represents information about a single device
type DeviceInfo struct {
	ID       string            `json:"id" jsonschema:"Device identifier"`
	Type     string            `json:"type" jsonschema:"Device type (led, sensor, motor, lcd)"`
	Location string            `json:"location,omitempty" jsonschema:"Device location"`
	State    string            `json:"state,omitempty" jsonschema:"Current state (if applicable)"`
	Metadata map[string]string `json:"metadata,omitempty" jsonschema:"Additional device metadata"`
}

// ListDevicesOutput defines the output of the list_devices tool
type ListDevicesOutput struct {
	Success     bool         `json:"success" jsonschema:"Whether the operation succeeded"`
	Message     string       `json:"message" jsonschema:"Human-readable result message"`
	DeviceCount int          `json:"device_count" jsonschema:"Number of devices found"`
	Devices     []DeviceInfo `json:"devices" jsonschema:"List of devices"`
}

// ExecuteListDevices enumerates available devices
func (t *DevicesTool) ExecuteListDevices(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input ListDevicesInput,
) (*mcp.CallToolResult, ListDevicesOutput, error) {
	t.logger.Info("Executing list_devices",
		slog.String("device", input.DeviceName),
	)

	devices := []DeviceInfo{}

	// Determine which device types to query
	queryLEDs := input.DeviceType == nil || *input.DeviceType == "led"
	querySensors := input.DeviceType == nil || *input.DeviceType == "sensor"
	queryMotors := input.DeviceType == nil || *input.DeviceType == "motor"
	queryLCD := input.DeviceType == nil || *input.DeviceType == "lcd"

	// Query LEDs
	if queryLEDs {
		leds, err := t.listLEDs(ctx, input)
		if err != nil {
			t.logger.Warn("Failed to list LEDs", slog.Any("error", err))
		} else {
			devices = append(devices, leds...)
		}
	}

	// Query Sensors
	if querySensors {
		sensors, err := t.listSensors(ctx, input)
		if err != nil {
			t.logger.Warn("Failed to list sensors", slog.Any("error", err))
		} else {
			devices = append(devices, sensors...)
		}
	}

	// Query Motors
	if queryMotors {
		motors, err := t.listMotors(ctx, input)
		if err != nil {
			t.logger.Warn("Failed to list motors", slog.Any("error", err))
		} else {
			devices = append(devices, motors...)
		}
	}

	// Query LCD
	if queryLCD {
		lcd, err := t.getLCDInfo(ctx, input)
		if err != nil {
			t.logger.Warn("Failed to get LCD info", slog.Any("error", err))
		} else if lcd != nil {
			devices = append(devices, *lcd)
		}
	}

	return nil, ListDevicesOutput{
		Success:     true,
		Message:     fmt.Sprintf("Found %d devices", len(devices)),
		DeviceCount: len(devices),
		Devices:     devices,
	}, nil
}

// listLEDs retrieves LED device information
func (t *DevicesTool) listLEDs(ctx context.Context, input ListDevicesInput) ([]DeviceInfo, error) {
	path := "/leds"
	if input.FilterLocation != nil && *input.FilterLocation != "" {
		path = fmt.Sprintf("/leds/filter?location=%s", *input.FilterLocation)
	}

	resp, err := t.client.Get(ctx, input.DeviceName, path)
	if err != nil {
		return nil, err
	}

	ledsMap, ok := resp.Data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected response format")
	}

	devices := make([]DeviceInfo, 0, len(ledsMap))
	for ledID, ledData := range ledsMap {
		ledMap, ok := ledData.(map[string]any)
		if !ok {
			continue
		}

		device := DeviceInfo{
			ID:       ledID,
			Type:     "led",
			Metadata: make(map[string]string),
		}

		if color, ok := ledMap["color"].(string); ok {
			device.Metadata["color"] = color
		}
		if location, ok := ledMap["location"].(string); ok {
			device.Location = location
		}
		if state, ok := ledMap["state"].(bool); ok {
			if state {
				device.State = "on"
			} else {
				device.State = "off"
			}
		}

		devices = append(devices, device)
	}

	return devices, nil
}

// listSensors retrieves sensor device information
func (t *DevicesTool) listSensors(ctx context.Context, input ListDevicesInput) ([]DeviceInfo, error) {
	path := "/sensors"
	if input.FilterLocation != nil && *input.FilterLocation != "" {
		path = fmt.Sprintf("/sensors/filter?location=%s", *input.FilterLocation)
	}

	resp, err := t.client.Get(ctx, input.DeviceName, path)
	if err != nil {
		return nil, err
	}

	sensorsMap, ok := resp.Data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected response format")
	}

	devices := make([]DeviceInfo, 0, len(sensorsMap))
	for sensorID, sensorData := range sensorsMap {
		sensorMap, ok := sensorData.(map[string]any)
		if !ok {
			continue
		}

		device := DeviceInfo{
			ID:       sensorID,
			Type:     "sensor",
			Metadata: make(map[string]string),
		}

		if sensorType, ok := sensorMap["type"].(string); ok {
			device.Metadata["sensor_type"] = sensorType
		}
		if location, ok := sensorMap["location"].(string); ok {
			device.Location = location
		}
		if unit, ok := sensorMap["unit"].(string); ok {
			device.Metadata["unit"] = unit
		}

		devices = append(devices, device)
	}

	return devices, nil
}

// listMotors retrieves motor device information
func (t *DevicesTool) listMotors(ctx context.Context, input ListDevicesInput) ([]DeviceInfo, error) {
	path := "/motors"
	if input.FilterLocation != nil && *input.FilterLocation != "" {
		path = fmt.Sprintf("/motors/filter?location=%s", *input.FilterLocation)
	}

	resp, err := t.client.Get(ctx, input.DeviceName, path)
	if err != nil {
		return nil, err
	}

	motorsMap, ok := resp.Data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected response format")
	}

	devices := make([]DeviceInfo, 0, len(motorsMap))
	for motorID, motorData := range motorsMap {
		motorMap, ok := motorData.(map[string]any)
		if !ok {
			continue
		}

		device := DeviceInfo{
			ID:       motorID,
			Type:     "motor",
			Metadata: make(map[string]string),
		}

		if motorType, ok := motorMap["type"].(string); ok {
			device.Metadata["motor_type"] = motorType
		}
		if location, ok := motorMap["location"].(string); ok {
			device.Location = location
		}
		if state, ok := motorMap["state"].(bool); ok {
			if state {
				device.State = "running"
			} else {
				device.State = "stopped"
			}
		}

		devices = append(devices, device)
	}

	return devices, nil
}

// getLCDInfo retrieves LCD device information
func (t *DevicesTool) getLCDInfo(ctx context.Context, input ListDevicesInput) (*DeviceInfo, error) {
	resp, err := t.client.Get(ctx, input.DeviceName, "/lcd")
	if err != nil {
		return nil, err
	}

	lcdMap, ok := resp.Data.(map[string]any)
	if !ok {
		return nil, fmt.Errorf("unexpected response format")
	}

	device := &DeviceInfo{
		ID:       "lcd",
		Type:     "lcd",
		Metadata: make(map[string]string),
	}

	if maxChars, ok := lcdMap["max_chars"].(float64); ok {
		device.Metadata["max_chars"] = fmt.Sprintf("%d", int(maxChars))
	}
	if maxLines, ok := lcdMap["max_lines"].(float64); ok {
		device.Metadata["max_lines"] = fmt.Sprintf("%d", int(maxLines))
	}
	if charsPerLine, ok := lcdMap["chars_per_line"].(float64); ok {
		device.Metadata["chars_per_line"] = fmt.Sprintf("%d", int(charsPerLine))
	}

	return device, nil
}

// GetDeviceStatusInput defines the input parameters for the get_device_status tool
type GetDeviceStatusInput struct {
	DeviceName string `json:"device_name" jsonschema:"Name of the device to query (from config)"`
	DeviceType string `json:"device_type" jsonschema:"Device type: led, sensor, or motor"`
	DeviceID   string `json:"device_id" jsonschema:"Device identifier"`
}

// DeviceStatus represents detailed status of a device
type DeviceStatus struct {
	ID       string            `json:"id" jsonschema:"Device identifier"`
	Type     string            `json:"type" jsonschema:"Device type"`
	Location string            `json:"location,omitempty" jsonschema:"Device location"`
	State    map[string]any    `json:"state" jsonschema:"Current device state"`
	Metadata map[string]string `json:"metadata,omitempty" jsonschema:"Additional device metadata"`
}

// GetDeviceStatusOutput defines the output of the get_device_status tool
type GetDeviceStatusOutput struct {
	Success bool          `json:"success" jsonschema:"Whether the operation succeeded"`
	Message string        `json:"message" jsonschema:"Human-readable result message"`
	Status  *DeviceStatus `json:"status,omitempty" jsonschema:"Device status"`
}

// ExecuteGetDeviceStatus gets detailed state of a specific device
func (t *DevicesTool) ExecuteGetDeviceStatus(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input GetDeviceStatusInput,
) (*mcp.CallToolResult, GetDeviceStatusOutput, error) {
	t.logger.Info("Executing get_device_status",
		slog.String("device", input.DeviceName),
		slog.String("device_type", input.DeviceType),
		slog.String("device_id", input.DeviceID),
	)

	// Validate device type
	if input.DeviceType != "led" && input.DeviceType != "sensor" && input.DeviceType != "motor" {
		return nil, GetDeviceStatusOutput{}, fmt.Errorf("invalid device_type: %s (must be led, sensor, or motor)", input.DeviceType)
	}

	var path string
	switch input.DeviceType {
	case "led":
		path = fmt.Sprintf("/leds/%s", input.DeviceID)
	case "sensor":
		path = fmt.Sprintf("/sensors/%s", input.DeviceID)
	case "motor":
		path = fmt.Sprintf("/motors/%s", input.DeviceID)
	}

	resp, err := t.client.Get(ctx, input.DeviceName, path)
	if err != nil {
		t.logger.Error("Failed to get device status",
			slog.String("device", input.DeviceName),
			slog.String("device_type", input.DeviceType),
			slog.String("device_id", input.DeviceID),
			slog.Any("error", err),
		)
		return nil, GetDeviceStatusOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to get status for %s %s: %v", input.DeviceType, input.DeviceID, err),
		}, nil
	}

	deviceData, ok := resp.Data.(map[string]any)
	if !ok {
		return nil, GetDeviceStatusOutput{
			Success: false,
			Message: "Unexpected response format from device",
		}, nil
	}

	status := &DeviceStatus{
		ID:       input.DeviceID,
		Type:     input.DeviceType,
		State:    make(map[string]any),
		Metadata: make(map[string]string),
	}

	// Extract common fields
	if location, ok := deviceData["location"].(string); ok {
		status.Location = location
	}

	// Extract type-specific state
	switch input.DeviceType {
	case "led":
		if color, ok := deviceData["color"].(string); ok {
			status.Metadata["color"] = color
		}
		if state, ok := deviceData["state"].(bool); ok {
			status.State["on"] = state
		}

	case "sensor":
		if sensorType, ok := deviceData["type"].(string); ok {
			status.Metadata["sensor_type"] = sensorType
		}
		if unit, ok := deviceData["unit"].(string); ok {
			status.Metadata["unit"] = unit
		}
		// Include current reading if available
		if calibratedValue, ok := deviceData["calibrated_value"].(float64); ok {
			status.State["calibrated_value"] = calibratedValue
		}
		if rawValue, ok := deviceData["raw_value"].(float64); ok {
			status.State["raw_value"] = int(rawValue)
		}

	case "motor":
		if motorType, ok := deviceData["type"].(string); ok {
			status.Metadata["motor_type"] = motorType
		}
		if state, ok := deviceData["state"].(bool); ok {
			status.State["running"] = state
		}
	}

	return nil, GetDeviceStatusOutput{
		Success: true,
		Message: fmt.Sprintf("Successfully retrieved status for %s %s", input.DeviceType, input.DeviceID),
		Status:  status,
	}, nil
}

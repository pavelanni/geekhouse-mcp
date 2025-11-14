package tools

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pavelanni/geekhouse-mcp/internal/rest"
)

// SensorTool handles sensor reading operations
type SensorTool struct {
	client *rest.Client
	logger *slog.Logger
}

// NewSensorTool creates a new sensor tool
func NewSensorTool(client *rest.Client, logger *slog.Logger) *SensorTool {
	return &SensorTool{
		client: client,
		logger: logger,
	}
}

// ReadSensorsInput defines the input parameters for the read_sensors tool
type ReadSensorsInput struct {
	DeviceName     string  `json:"device_name" jsonschema:"Name of the device to read sensors from (from config)"`
	SensorID       *string `json:"sensor_id,omitempty" jsonschema:"Specific sensor identifier"`
	FilterType     *string `json:"filter_type,omitempty" jsonschema:"Filter by sensor type: light, temperature, or water"`
	FilterLocation *string `json:"filter_location,omitempty" jsonschema:"Filter by location"`
	IncludeRaw     bool    `json:"include_raw,omitempty" jsonschema:"Include raw ADC values"`
}

// SensorReading represents a single sensor reading
type SensorReading struct {
	ID              string  `json:"id" jsonschema:"Sensor identifier"`
	Type            string  `json:"type" jsonschema:"Sensor type (light, temperature, water)"`
	Location        string  `json:"location" jsonschema:"Sensor location"`
	CalibratedValue float64 `json:"calibrated_value" jsonschema:"Calibrated sensor value"`
	Unit            string  `json:"unit" jsonschema:"Unit of measurement"`
	RawValue        *int    `json:"raw_value,omitempty" jsonschema:"Raw ADC value (if requested)"`
}

// ReadSensorsOutput defines the output of the read_sensors tool
type ReadSensorsOutput struct {
	Success      bool            `json:"success" jsonschema:"Whether the operation succeeded"`
	Message      string          `json:"message" jsonschema:"Human-readable result message"`
	SensorCount  int             `json:"sensor_count" jsonschema:"Number of sensors read"`
	Readings     []SensorReading `json:"readings" jsonschema:"Sensor readings"`
}

// Execute reads sensor values
func (t *SensorTool) Execute(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input ReadSensorsInput,
) (*mcp.CallToolResult, ReadSensorsOutput, error) {
	t.logger.Info("Executing read_sensors",
		slog.String("device", input.DeviceName),
	)

	// Case 1: Read specific sensor by ID
	if input.SensorID != nil && *input.SensorID != "" {
		return t.readSpecificSensor(ctx, input)
	}

	// Case 2: Read all sensors or filtered sensors
	return t.readFilteredSensors(ctx, input)
}

// readSpecificSensor reads a single sensor by ID
func (t *SensorTool) readSpecificSensor(
	ctx context.Context,
	input ReadSensorsInput,
) (*mcp.CallToolResult, ReadSensorsOutput, error) {
	sensorID := *input.SensorID
	path := fmt.Sprintf("/sensors/%s/value", sensorID)

	resp, err := t.client.Get(ctx, input.DeviceName, path)
	if err != nil {
		t.logger.Error("Failed to read sensor",
			slog.String("device", input.DeviceName),
			slog.String("sensor_id", sensorID),
			slog.Any("error", err),
		)
		return nil, ReadSensorsOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to read sensor %s: %v", sensorID, err),
		}, nil
	}

	// Parse sensor data
	sensorData, ok := resp.Data.(map[string]any)
	if !ok {
		return nil, ReadSensorsOutput{
			Success: false,
			Message: "Unexpected response format from device",
		}, nil
	}

	reading := t.parseSensorReading(sensorData, input.IncludeRaw)

	return nil, ReadSensorsOutput{
		Success:     true,
		Message:     fmt.Sprintf("Successfully read sensor %s", sensorID),
		SensorCount: 1,
		Readings:    []SensorReading{reading},
	}, nil
}

// readFilteredSensors reads multiple sensors based on filter criteria
func (t *SensorTool) readFilteredSensors(
	ctx context.Context,
	input ReadSensorsInput,
) (*mcp.CallToolResult, ReadSensorsOutput, error) {
	// First, get list of sensors
	filterPath := "/sensors"
	queryParams := ""

	if input.FilterType != nil && *input.FilterType != "" {
		if queryParams == "" {
			queryParams = "?"
		} else {
			queryParams += "&"
		}
		queryParams += fmt.Sprintf("type=%s", *input.FilterType)
	}

	if input.FilterLocation != nil && *input.FilterLocation != "" {
		if queryParams == "" {
			queryParams = "?"
		} else {
			queryParams += "&"
		}
		queryParams += fmt.Sprintf("location=%s", *input.FilterLocation)
	}

	if queryParams != "" {
		filterPath = "/sensors/filter" + queryParams
	}

	// Get the list of sensors
	resp, err := t.client.Get(ctx, input.DeviceName, filterPath)
	if err != nil {
		t.logger.Error("Failed to get sensor list",
			slog.String("device", input.DeviceName),
			slog.String("filter_path", filterPath),
			slog.Any("error", err),
		)
		return nil, ReadSensorsOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to get sensor list: %v", err),
		}, nil
	}

	// Parse sensor list (API returns map[string]any not array)
	sensorsMap, ok := resp.Data.(map[string]any)
	if !ok {
		t.logger.Error("Unexpected response format for sensor list")
		return nil, ReadSensorsOutput{
			Success: false,
			Message: "Unexpected response format from device",
		}, nil
	}

	if len(sensorsMap) == 0 {
		return nil, ReadSensorsOutput{
			Success:     true,
			Message:     "No sensors matched the filter criteria",
			SensorCount: 0,
			Readings:    []SensorReading{},
		}, nil
	}

	// Read each sensor
	readings := make([]SensorReading, 0, len(sensorsMap))

	for sensorID := range sensorsMap {

		// Read this sensor's value
		path := fmt.Sprintf("/sensors/%s/value", sensorID)
		valueResp, err := t.client.Get(ctx, input.DeviceName, path)
		if err != nil {
			t.logger.Warn("Failed to read sensor",
				slog.String("sensor_id", sensorID),
				slog.Any("error", err),
			)
			continue
		}

		// Parse sensor reading
		sensorData, ok := valueResp.Data.(map[string]any)
		if !ok {
			continue
		}

		reading := t.parseSensorReading(sensorData, input.IncludeRaw)
		readings = append(readings, reading)
	}

	return nil, ReadSensorsOutput{
		Success:     len(readings) > 0,
		Message:     fmt.Sprintf("Successfully read %d sensors", len(readings)),
		SensorCount: len(readings),
		Readings:    readings,
	}, nil
}

// parseSensorReading converts API response to SensorReading struct
func (t *SensorTool) parseSensorReading(data map[string]any, includeRaw bool) SensorReading {
	reading := SensorReading{}

	if id, ok := data["id"].(string); ok {
		reading.ID = id
	}
	if sensorType, ok := data["type"].(string); ok {
		reading.Type = sensorType
	}
	if location, ok := data["location"].(string); ok {
		reading.Location = location
	}
	if unit, ok := data["unit"].(string); ok {
		reading.Unit = unit
	}

	// Calibrated value (can be float64 or converted from other types)
	if calibratedValue, ok := data["calibrated_value"].(float64); ok {
		reading.CalibratedValue = calibratedValue
	} else if calibratedValueInt, ok := data["calibrated_value"].(int); ok {
		reading.CalibratedValue = float64(calibratedValueInt)
	}

	// Raw value (optional)
	if includeRaw {
		if rawValue, ok := data["raw_value"].(float64); ok {
			rawInt := int(rawValue)
			reading.RawValue = &rawInt
		} else if rawValueInt, ok := data["raw_value"].(int); ok {
			reading.RawValue = &rawValueInt
		}
	}

	return reading
}

// ConfigureSensorInput defines the input parameters for the configure_sensor tool
type ConfigureSensorInput struct {
	DeviceName      string         `json:"device_name" jsonschema:"Name of the device (from config)"`
	SensorID        string         `json:"sensor_id" jsonschema:"Sensor identifier to configure"`
	CalibrationType string         `json:"calibration_type" jsonschema:"Calibration type: linear or polynomial"`
	Parameters      map[string]any `json:"parameters" jsonschema:"Calibration parameters (m, b for linear; coefficients array for polynomial)"`
}

// ConfigureSensorOutput defines the output of the configure_sensor tool
type ConfigureSensorOutput struct {
	Success         bool           `json:"success" jsonschema:"Whether the operation succeeded"`
	Message         string         `json:"message" jsonschema:"Human-readable result message"`
	SensorID        string         `json:"sensor_id" jsonschema:"Sensor ID that was configured"`
	CalibrationType string         `json:"calibration_type" jsonschema:"Calibration type applied"`
	Parameters      map[string]any `json:"parameters" jsonschema:"Calibration parameters applied"`
}

// ExecuteConfigureSensor updates sensor calibration configuration
func (t *SensorTool) ExecuteConfigureSensor(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input ConfigureSensorInput,
) (*mcp.CallToolResult, ConfigureSensorOutput, error) {
	t.logger.Info("Executing configure_sensor",
		slog.String("device", input.DeviceName),
		slog.String("sensor_id", input.SensorID),
		slog.String("calibration_type", input.CalibrationType),
	)

	// Validate calibration type
	if input.CalibrationType != "linear" && input.CalibrationType != "polynomial" {
		return nil, ConfigureSensorOutput{}, fmt.Errorf("invalid calibration_type: %s (must be linear or polynomial)", input.CalibrationType)
	}

	// Validate parameters based on type
	if input.CalibrationType == "linear" {
		if _, hasM := input.Parameters["m"]; !hasM {
			return nil, ConfigureSensorOutput{}, fmt.Errorf("linear calibration requires 'm' parameter")
		}
		if _, hasB := input.Parameters["b"]; !hasB {
			return nil, ConfigureSensorOutput{}, fmt.Errorf("linear calibration requires 'b' parameter")
		}
	} else if input.CalibrationType == "polynomial" {
		if _, hasCoeffs := input.Parameters["coefficients"]; !hasCoeffs {
			return nil, ConfigureSensorOutput{}, fmt.Errorf("polynomial calibration requires 'coefficients' parameter")
		}
	}

	// Build request body
	configBody := map[string]any{
		"type":   input.CalibrationType,
		"params": input.Parameters,
	}

	path := fmt.Sprintf("/sensors/%s/config", input.SensorID)

	_, err := t.client.Post(ctx, input.DeviceName, path, configBody)
	if err != nil {
		t.logger.Error("Failed to configure sensor",
			slog.String("device", input.DeviceName),
			slog.String("sensor_id", input.SensorID),
			slog.Any("error", err),
		)
		return nil, ConfigureSensorOutput{
			Success:  false,
			Message:  fmt.Sprintf("Failed to configure sensor %s: %v", input.SensorID, err),
			SensorID: input.SensorID,
		}, nil
	}

	t.logger.Info("Sensor configured successfully",
		slog.String("device", input.DeviceName),
		slog.String("sensor_id", input.SensorID),
		slog.String("calibration_type", input.CalibrationType),
	)

	return nil, ConfigureSensorOutput{
		Success:         true,
		Message:         fmt.Sprintf("Successfully configured sensor %s with %s calibration", input.SensorID, input.CalibrationType),
		SensorID:        input.SensorID,
		CalibrationType: input.CalibrationType,
		Parameters:      input.Parameters,
	}, nil
}

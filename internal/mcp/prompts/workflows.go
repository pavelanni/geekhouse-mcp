package prompts

import (
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// GetSystemStatusPrompt returns the system-status prompt template
// Provides a comprehensive status report of all devices and sensors
func GetSystemStatusPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "system-status",
		Description: "Get comprehensive status report of all devices and sensors",
		Arguments:   nil, // No arguments needed
	}
}

// GetSystemStatusMessages returns the messages for system-status prompt
func GetSystemStatusMessages() []*mcp.PromptMessage {
	return []*mcp.PromptMessage{
		{
			Role: "user",
			Content: &mcp.TextContent{
				Text: `Please check the status of all devices in the IoT system:
1. Read all sensor values
2. Check state of all LEDs
3. Check motor status
4. Provide a summary report

Format the output clearly with sections for each device type.`,
			},
		},
	}
}

// GetLightsOutPrompt returns the lights-out prompt template
// Turns off all lights in the system
func GetLightsOutPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "lights-out",
		Description: "Turn off all lights in the system",
		Arguments:   nil, // No arguments needed
	}
}

// GetLightsOutMessages returns the messages for lights-out prompt
func GetLightsOutMessages() []*mcp.PromptMessage {
	return []*mcp.PromptMessage{
		{
			Role: "user",
			Content: &mcp.TextContent{
				Text: "Turn off all LEDs in the system and confirm completion",
			},
		},
	}
}

// GetSensorReportPrompt returns the sensor-report prompt template
// Generates formatted report of all sensor readings
func GetSensorReportPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "sensor-report",
		Description: "Generate formatted report of all sensor readings",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "sensor_type",
				Description: "Optional: Focus on specific sensor type (light, temperature, water)",
				Required:    false,
			},
			{
				Name:        "location",
				Description: "Optional: Focus on specific location (roof, garden, internal)",
				Required:    false,
			},
		},
	}
}

// GetSensorReportMessages returns the messages for sensor-report prompt
func GetSensorReportMessages(sensorType, location string) []*mcp.PromptMessage {
	text := "Read all sensors"
	if sensorType != "" {
		text += " of type " + sensorType
	}
	if location != "" {
		text += " at location " + location
	}
	text += " and create a formatted report with units"

	return []*mcp.PromptMessage{
		{
			Role: "user",
			Content: &mcp.TextContent{
				Text: text,
			},
		},
	}
}

// GetCalibrateSensorPrompt returns the calibrate-sensor prompt template
// Guides through sensor calibration process
func GetCalibrateSensorPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "calibrate-sensor",
		Description: "Guide through sensor calibration process",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "sensor_id",
				Description: "Sensor to calibrate (e.g., 1, 2, 3, 4)",
				Required:    true,
			},
		},
	}
}

// GetCalibrateSensorMessages returns the messages for calibrate-sensor prompt
func GetCalibrateSensorMessages(sensorID string) []*mcp.PromptMessage {
	return []*mcp.PromptMessage{
		{
			Role: "user",
			Content: &mcp.TextContent{
				Text: `Guide me through calibrating sensor ` + sensorID + `:
1. Read current raw value from the sensor
2. Ask me for the actual measured value
3. Calculate calibration parameters (linear: m and b)
4. Apply the calibration to the sensor
5. Verify the calibrated reading

Explain each step clearly.`,
			},
		},
	}
}

// GetEmergencyShutdownPrompt returns the emergency-shutdown prompt template
// Safe shutdown sequence for all devices
func GetEmergencyShutdownPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "emergency-shutdown",
		Description: "Safe shutdown sequence for all devices",
		Arguments:   nil, // No arguments needed
	}
}

// GetEmergencyShutdownMessages returns the messages for emergency-shutdown prompt
func GetEmergencyShutdownMessages() []*mcp.PromptMessage {
	return []*mcp.PromptMessage{
		{
			Role: "user",
			Content: &mcp.TextContent{
				Text: `Execute emergency shutdown:
1. Stop all motors
2. Turn off all LEDs
3. Display "SHUTDOWN" on LCD
4. Confirm all devices are off`,
			},
		},
	}
}

// GetMonitorSensorPrompt returns the monitor-sensor prompt template
// Set up real-time monitoring of a sensor
func GetMonitorSensorPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "monitor-sensor",
		Description: "Set up real-time monitoring of a sensor",
		Arguments: []*mcp.PromptArgument{
			{
				Name:        "sensor_id",
				Description: "Sensor to monitor (e.g., 1, 2, 3, 4)",
				Required:    true,
			},
			{
				Name:        "threshold",
				Description: "Optional: Alert threshold value",
				Required:    false,
			},
		},
	}
}

// GetMonitorSensorMessages returns the messages for monitor-sensor prompt
func GetMonitorSensorMessages(sensorID, threshold string) []*mcp.PromptMessage {
	text := "Monitor sensor " + sensorID
	if threshold != "" {
		text += " and alert if value crosses " + threshold
	}
	text += ". Create a monitoring script that reads the sensor periodically and saves the data to a timestamped file."

	return []*mcp.PromptMessage{
		{
			Role: "user",
			Content: &mcp.TextContent{
				Text: text,
			},
		},
	}
}

// GetDeviceInventoryPrompt returns the device-inventory prompt template
// List all available devices with capabilities
func GetDeviceInventoryPrompt() *mcp.Prompt {
	return &mcp.Prompt{
		Name:        "device-inventory",
		Description: "List all available devices with capabilities",
		Arguments:   nil, // No arguments needed
	}
}

// GetDeviceInventoryMessages returns the messages for device-inventory prompt
func GetDeviceInventoryMessages() []*mcp.PromptMessage {
	return []*mcp.PromptMessage{
		{
			Role: "user",
			Content: &mcp.TextContent{
				Text: "Enumerate all devices and display in organized format by type and location",
			},
		},
	}
}

// PromptHandler handles prompt get requests
type PromptHandler struct {
	logger *slog.Logger
}

// NewPromptHandler creates a new prompt handler
func NewPromptHandler(logger *slog.Logger) *PromptHandler {
	return &PromptHandler{
		logger: logger,
	}
}

// GetPromptMessages returns the messages for a specific prompt
func (h *PromptHandler) GetPromptMessages(name string, arguments map[string]string) ([]*mcp.PromptMessage, error) {
	h.logger.Debug("Getting prompt messages",
		slog.String("prompt", name),
		slog.Any("arguments", arguments),
	)

	switch name {
	case "system-status":
		return GetSystemStatusMessages(), nil
	case "lights-out":
		return GetLightsOutMessages(), nil
	case "sensor-report":
		sensorType := arguments["sensor_type"]
		location := arguments["location"]
		return GetSensorReportMessages(sensorType, location), nil
	case "calibrate-sensor":
		sensorID := arguments["sensor_id"]
		return GetCalibrateSensorMessages(sensorID), nil
	case "emergency-shutdown":
		return GetEmergencyShutdownMessages(), nil
	case "monitor-sensor":
		sensorID := arguments["sensor_id"]
		threshold := arguments["threshold"]
		return GetMonitorSensorMessages(sensorID, threshold), nil
	case "device-inventory":
		return GetDeviceInventoryMessages(), nil
	default:
		return nil, nil
	}
}

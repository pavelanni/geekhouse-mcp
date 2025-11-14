package tools

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pavelanni/geekhouse-mcp/internal/rest"
)

// LightingTool handles LED control operations
type LightingTool struct {
	client *rest.Client
	logger *slog.Logger
}

// NewLightingTool creates a new lighting control tool
func NewLightingTool(client *rest.Client, logger *slog.Logger) *LightingTool {
	return &LightingTool{
		client: client,
		logger: logger,
	}
}

// ControlLightingInput defines the input parameters for the control_lighting tool
type ControlLightingInput struct {
	DeviceName     string  `json:"device_name" jsonschema:"Name of the device to control (from config)"`
	Action         string  `json:"action" jsonschema:"Action to perform on LEDs: on, off, or toggle"`
	LEDID          *string `json:"led_id,omitempty" jsonschema:"Specific LED identifier (e.g. yellow_roof)"`
	FilterColor    *string `json:"filter_color,omitempty" jsonschema:"Target all LEDs of this color"`
	FilterLocation *string `json:"filter_location,omitempty" jsonschema:"Target all LEDs at this location"`
}

// ControlLightingOutput defines the output of the control_lighting tool
type ControlLightingOutput struct {
	Success   bool     `json:"success" jsonschema:"Whether the operation succeeded"`
	Message   string   `json:"message" jsonschema:"Human-readable result message"`
	LEDsCount int      `json:"leds_affected" jsonschema:"Number of LEDs affected"`
	LEDs      []string `json:"leds,omitempty" jsonschema:"List of LED IDs that were controlled"`
}

// Execute performs the lighting control operation
func (t *LightingTool) Execute(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input ControlLightingInput,
) (*mcp.CallToolResult, ControlLightingOutput, error) {
	t.logger.Info("Executing control_lighting",
		slog.String("device", input.DeviceName),
		slog.String("action", input.Action),
	)

	// Validate action
	if input.Action != "on" && input.Action != "off" && input.Action != "toggle" {
		return nil, ControlLightingOutput{}, fmt.Errorf("invalid action: %s (must be on, off, or toggle)", input.Action)
	}

	// Case 1: Control specific LED by ID
	if input.LEDID != nil && *input.LEDID != "" {
		return t.controlSpecificLED(ctx, input)
	}

	// Case 2: Control LEDs by filter
	return t.controlFilteredLEDs(ctx, input)
}

// controlSpecificLED controls a single LED by ID
func (t *LightingTool) controlSpecificLED(
	ctx context.Context,
	input ControlLightingInput,
) (*mcp.CallToolResult, ControlLightingOutput, error) {
	ledID := *input.LEDID
	path := fmt.Sprintf("/leds/%s/%s", ledID, input.Action)

	_, err := t.client.Post(ctx, input.DeviceName, path, nil)
	if err != nil {
		t.logger.Error("Failed to control LED",
			slog.String("device", input.DeviceName),
			slog.String("led_id", ledID),
			slog.String("action", input.Action),
			slog.Any("error", err),
		)
		return nil, ControlLightingOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to control LED %s: %v", ledID, err),
		}, nil
	}

	t.logger.Info("LED controlled successfully",
		slog.String("device", input.DeviceName),
		slog.String("led_id", ledID),
		slog.String("action", input.Action),
	)

	return nil, ControlLightingOutput{
		Success:   true,
		Message:   fmt.Sprintf("Successfully turned %s LED %s", input.Action, ledID),
		LEDsCount: 1,
		LEDs:      []string{ledID},
	}, nil
}

// controlFilteredLEDs controls multiple LEDs based on filter criteria
func (t *LightingTool) controlFilteredLEDs(
	ctx context.Context,
	input ControlLightingInput,
) (*mcp.CallToolResult, ControlLightingOutput, error) {
	// First, get all LEDs (or filtered LEDs)
	filterPath := "/leds"
	queryParams := ""

	if input.FilterColor != nil && *input.FilterColor != "" {
		if queryParams == "" {
			queryParams = "?"
		} else {
			queryParams += "&"
		}
		queryParams += fmt.Sprintf("color=%s", *input.FilterColor)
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
		filterPath = "/leds/filter" + queryParams
	}

	// Get the list of LEDs
	resp, err := t.client.Get(ctx, input.DeviceName, filterPath)
	if err != nil {
		t.logger.Error("Failed to get LED list",
			slog.String("device", input.DeviceName),
			slog.String("filter_path", filterPath),
			slog.Any("error", err),
		)
		return nil, ControlLightingOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to get LED list: %v", err),
		}, nil
	}

	// Parse LED list from response (API returns map[string]any not array)
	ledsMap, ok := resp.Data.(map[string]any)
	if !ok {
		t.logger.Error("Unexpected response format for LED list")
		return nil, ControlLightingOutput{
			Success: false,
			Message: "Unexpected response format from device",
		}, nil
	}

	if len(ledsMap) == 0 {
		return nil, ControlLightingOutput{
			Success:   true,
			Message:   "No LEDs matched the filter criteria",
			LEDsCount: 0,
		}, nil
	}

	// Control each LED
	ledIDs := make([]string, 0, len(ledsMap))
	successCount := 0

	for ledID := range ledsMap {
		ledIDs = append(ledIDs, ledID)

		// Send control command to this LED
		path := fmt.Sprintf("/leds/%s/%s", ledID, input.Action)
		_, err := t.client.Post(ctx, input.DeviceName, path, nil)
		if err != nil {
			t.logger.Warn("Failed to control LED",
				slog.String("led_id", ledID),
				slog.Any("error", err),
			)
		} else {
			successCount++
		}
	}

	return nil, ControlLightingOutput{
		Success:   successCount > 0,
		Message:   fmt.Sprintf("Successfully controlled %d of %d LEDs", successCount, len(ledIDs)),
		LEDsCount: successCount,
		LEDs:      ledIDs,
	}, nil
}

package tools

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pavelanni/geekhouse-mcp/internal/rest"
)

// MotorTool handles motor control operations
type MotorTool struct {
	client *rest.Client
	logger *slog.Logger
}

// NewMotorTool creates a new motor control tool
func NewMotorTool(client *rest.Client, logger *slog.Logger) *MotorTool {
	return &MotorTool{
		client: client,
		logger: logger,
	}
}

// ControlMotorInput defines the input parameters for the control_motor tool
type ControlMotorInput struct {
	DeviceName      string  `json:"device_name" jsonschema:"Name of the device to control (from config)"`
	MotorID         string  `json:"motor_id" jsonschema:"Motor identifier"`
	Action          string  `json:"action" jsonschema:"Action to perform: start or stop"`
	Direction       *string `json:"direction,omitempty" jsonschema:"Direction: cw (clockwise) or ccw (counter-clockwise), default: cw"`
	DurationSeconds *int    `json:"duration_seconds,omitempty" jsonschema:"Auto-stop after N seconds (optional)"`
}

// ControlMotorOutput defines the output of the control_motor tool
type ControlMotorOutput struct {
	Success   bool   `json:"success" jsonschema:"Whether the operation succeeded"`
	Message   string `json:"message" jsonschema:"Human-readable result message"`
	MotorID   string `json:"motor_id" jsonschema:"Motor ID that was controlled"`
	Action    string `json:"action" jsonschema:"Action performed"`
	Direction string `json:"direction,omitempty" jsonschema:"Direction (for start action)"`
	Duration  int    `json:"duration_seconds,omitempty" jsonschema:"Duration in seconds (for start action)"`
}

// Execute performs the motor control operation
func (t *MotorTool) Execute(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input ControlMotorInput,
) (*mcp.CallToolResult, ControlMotorOutput, error) {
	t.logger.Info("Executing control_motor",
		slog.String("device", input.DeviceName),
		slog.String("motor_id", input.MotorID),
		slog.String("action", input.Action),
	)

	// Validate action
	if input.Action != "start" && input.Action != "stop" {
		return nil, ControlMotorOutput{}, fmt.Errorf("invalid action: %s (must be start or stop)", input.Action)
	}

	if input.Action == "start" {
		return t.startMotor(ctx, input)
	}
	return t.stopMotor(ctx, input)
}

// startMotor starts a motor with optional direction and duration
func (t *MotorTool) startMotor(
	ctx context.Context,
	input ControlMotorInput,
) (*mcp.CallToolResult, ControlMotorOutput, error) {
	// Default direction to clockwise
	direction := "cw"
	if input.Direction != nil && *input.Direction != "" {
		direction = *input.Direction
		// Validate direction
		if direction != "cw" && direction != "ccw" {
			return nil, ControlMotorOutput{}, fmt.Errorf("invalid direction: %s (must be cw or ccw)", direction)
		}
	}

	// Build query parameters
	path := fmt.Sprintf("/motors/%s/on?direction=%s", input.MotorID, direction)

	if input.DurationSeconds != nil && *input.DurationSeconds > 0 {
		path += fmt.Sprintf("&seconds=%d", *input.DurationSeconds)
	}

	_, err := t.client.Post(ctx, input.DeviceName, path, nil)
	if err != nil {
		t.logger.Error("Failed to start motor",
			slog.String("device", input.DeviceName),
			slog.String("motor_id", input.MotorID),
			slog.String("direction", direction),
			slog.Any("error", err),
		)
		return nil, ControlMotorOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to start motor %s: %v", input.MotorID, err),
			MotorID: input.MotorID,
		}, nil
	}

	t.logger.Info("Motor started successfully",
		slog.String("device", input.DeviceName),
		slog.String("motor_id", input.MotorID),
		slog.String("direction", direction),
	)

	output := ControlMotorOutput{
		Success:   true,
		Message:   fmt.Sprintf("Successfully started motor %s", input.MotorID),
		MotorID:   input.MotorID,
		Action:    "start",
		Direction: direction,
	}

	if input.DurationSeconds != nil && *input.DurationSeconds > 0 {
		output.Duration = *input.DurationSeconds
		output.Message = fmt.Sprintf("Successfully started motor %s (%s) for %d seconds",
			input.MotorID, direction, *input.DurationSeconds)
	}

	return nil, output, nil
}

// stopMotor stops a motor
func (t *MotorTool) stopMotor(
	ctx context.Context,
	input ControlMotorInput,
) (*mcp.CallToolResult, ControlMotorOutput, error) {
	path := fmt.Sprintf("/motors/%s/off", input.MotorID)

	_, err := t.client.Post(ctx, input.DeviceName, path, nil)
	if err != nil {
		t.logger.Error("Failed to stop motor",
			slog.String("device", input.DeviceName),
			slog.String("motor_id", input.MotorID),
			slog.Any("error", err),
		)
		return nil, ControlMotorOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to stop motor %s: %v", input.MotorID, err),
			MotorID: input.MotorID,
		}, nil
	}

	t.logger.Info("Motor stopped successfully",
		slog.String("device", input.DeviceName),
		slog.String("motor_id", input.MotorID),
	)

	return nil, ControlMotorOutput{
		Success: true,
		Message: fmt.Sprintf("Successfully stopped motor %s", input.MotorID),
		MotorID: input.MotorID,
		Action:  "stop",
	}, nil
}

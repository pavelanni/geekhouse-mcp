package tools

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pavelanni/geekhouse-mcp/internal/rest"
)

// DisplayTool handles LCD display operations
type DisplayTool struct {
	client *rest.Client
	logger *slog.Logger
}

// NewDisplayTool creates a new display tool
func NewDisplayTool(client *rest.Client, logger *slog.Logger) *DisplayTool {
	return &DisplayTool{
		client: client,
		logger: logger,
	}
}

// DisplayMessageInput defines the input parameters for the display_message tool
type DisplayMessageInput struct {
	DeviceName string `json:"device_name" jsonschema:"Name of the device with LCD (from config)"`
	Text       string `json:"text" jsonschema:"Text to display on LCD (max 32 characters)"`
	ClearFirst bool   `json:"clear_first,omitempty" jsonschema:"Clear display before writing (default: true)"`
}

// DisplayMessageOutput defines the output of the display_message tool
type DisplayMessageOutput struct {
	Success bool   `json:"success" jsonschema:"Whether the operation succeeded"`
	Message string `json:"message" jsonschema:"Human-readable result message"`
	Text    string `json:"text" jsonschema:"Text that was displayed"`
}

// Execute displays a message on the LCD
func (t *DisplayTool) Execute(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input DisplayMessageInput,
) (*mcp.CallToolResult, DisplayMessageOutput, error) {
	t.logger.Info("Executing display_message",
		slog.String("device", input.DeviceName),
		slog.String("text", input.Text),
	)

	// Validate text length
	if len(input.Text) > 32 {
		return nil, DisplayMessageOutput{
			Success: false,
			Message: "Text exceeds maximum length of 32 characters",
		}, nil
	}

	// Prepare request body
	body := map[string]any{
		"text":        input.Text,
		"clear_first": input.ClearFirst,
	}

	// Send request to device
	_, err := t.client.Post(ctx, input.DeviceName, "/lcd", body)
	if err != nil {
		t.logger.Error("Failed to display message",
			slog.String("device", input.DeviceName),
			slog.String("text", input.Text),
			slog.Any("error", err),
		)
		return nil, DisplayMessageOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to display message: %v", err),
		}, nil
	}

	t.logger.Info("Message displayed successfully",
		slog.String("device", input.DeviceName),
		slog.String("text", input.Text),
	)

	return nil, DisplayMessageOutput{
		Success: true,
		Message: "Successfully displayed message on LCD",
		Text:    input.Text,
	}, nil
}

package resources

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"

	"github.com/pavelanni/geekhouse-mcp/internal/rest"
)

// APIStructureResource provides the API structure discovered via HATEOAS
// URI: api://structure
// This resource exposes the complete REST API structure from the Pico W device
type APIStructureResource struct {
	client *rest.Client
	logger *slog.Logger
}

// NewAPIStructureResource creates a new API structure resource provider
func NewAPIStructureResource(client *rest.Client, logger *slog.Logger) *APIStructureResource {
	return &APIStructureResource{
		client: client,
		logger: logger,
	}
}

// URI returns the unique identifier for this resource
// In MCP, resources are identified by URIs (like files in a filesystem)
func (r *APIStructureResource) URI() string {
	return "api://structure"
}

// Name returns a human-readable name for this resource
func (r *APIStructureResource) Name() string {
	return "API Structure"
}

// Description explains what this resource provides
func (r *APIStructureResource) Description() string {
	return "Complete HATEOAS API structure from Pico W device discovery"
}

// MimeType indicates the format of the resource content
// application/json means the resource contains JSON data
func (r *APIStructureResource) MimeType() string {
	return "application/json"
}

// Read fetches the current resource content
// This is called when Claude asks to read this resource
func (r *APIStructureResource) Read(ctx context.Context, deviceName string) (string, error) {
	r.logger.Info("Reading API structure resource",
		slog.String("uri", r.URI()),
		slog.String("device", deviceName),
	)

	// Query the root endpoint to get HATEOAS links
	resp, err := r.client.Get(ctx, deviceName, "/")
	if err != nil {
		r.logger.Error("Failed to fetch API structure",
			slog.String("device", deviceName),
			slog.Any("error", err),
		)
		return "", fmt.Errorf("failed to fetch API structure: %w", err)
	}

	// Convert the entire response (data + links) to pretty JSON
	data, err := json.MarshalIndent(resp, "", "  ")
	if err != nil {
		return "", fmt.Errorf("failed to marshal API structure: %w", err)
	}

	return string(data), nil
}

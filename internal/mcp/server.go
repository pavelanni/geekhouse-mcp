package mcp

import (
	"context"
	"fmt"
	"log/slog"

	"github.com/modelcontextprotocol/go-sdk/mcp"
	"github.com/pavelanni/geekhouse-mcp/internal/config"
	"github.com/pavelanni/geekhouse-mcp/internal/mcp/prompts"
	"github.com/pavelanni/geekhouse-mcp/internal/mcp/resources"
	"github.com/pavelanni/geekhouse-mcp/internal/mcp/tools"
	"github.com/pavelanni/geekhouse-mcp/internal/rest"
)

// Server represents the MCP server wrapper
type Server struct {
	config     *config.Config
	logger     *slog.Logger
	restClient *rest.Client
	mcpServer  *mcp.Server

	// Resources
	apiResource          *resources.APIStructureResource
	deviceResource       *resources.DeviceResource
	deviceListResource   *resources.DeviceListResource
	sensorStreamResource *resources.SensorStreamResource

	// Prompts
	promptHandler *prompts.PromptHandler
}

// NewServer creates a new MCP server instance
func NewServer(cfg *config.Config, logger *slog.Logger) (*Server, error) {
	// Create REST client for communicating with Pico W devices
	restClient, err := rest.NewClient(cfg, logger)
	if err != nil {
		return nil, fmt.Errorf("failed to create REST client: %w", err)
	}

	// Create MCP server with implementation details
	mcpServer := mcp.NewServer(
		&mcp.Implementation{
			Name:    "geekhouse-iot",
			Version: "1.0.0",
		},
		nil,
	)

	// Create resource providers
	apiResource := resources.NewAPIStructureResource(restClient, logger)
	deviceResource := resources.NewDeviceResource(restClient, logger)
	deviceListResource := resources.NewDeviceListResource(restClient, logger)
	sensorStreamResource := resources.NewSensorStreamResource(restClient, logger, 0) // Use default poll interval

	// Create prompt handler
	promptHandler := prompts.NewPromptHandler(logger)

	server := &Server{
		config:               cfg,
		logger:               logger,
		restClient:           restClient,
		mcpServer:            mcpServer,
		apiResource:          apiResource,
		deviceResource:       deviceResource,
		deviceListResource:   deviceListResource,
		sensorStreamResource: sensorStreamResource,
		promptHandler:        promptHandler,
	}

	// Register tools
	if err := server.registerTools(); err != nil {
		return nil, fmt.Errorf("failed to register tools: %w", err)
	}

	// Register resources
	if err := server.registerResources(); err != nil {
		return nil, fmt.Errorf("failed to register resources: %w", err)
	}

	// Register prompts
	if err := server.registerPrompts(); err != nil {
		return nil, fmt.Errorf("failed to register prompts: %w", err)
	}

	return server, nil
}

// registerTools registers all MCP tools with the server
func (s *Server) registerTools() error {
	// Create tool instances
	lightingTool := tools.NewLightingTool(s.restClient, s.logger)
	sensorTool := tools.NewSensorTool(s.restClient, s.logger)
	displayTool := tools.NewDisplayTool(s.restClient, s.logger)
	motorTool := tools.NewMotorTool(s.restClient, s.logger)
	devicesTool := tools.NewDevicesTool(s.restClient, s.logger)
	discoveryTool := tools.NewDiscoveryTool(s.logger)

	// Phase 1 tools
	// Register control_lighting tool
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "control_lighting",
		Description: "Control one or more LED lights by turning them on, off, or toggling. Supports filtering by color and location.",
	}, lightingTool.Execute)

	// Register read_sensors tool
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "read_sensors",
		Description: "Read sensor values with optional filtering by type (light, temperature, water) and location. Returns calibrated values with units.",
	}, sensorTool.Execute)

	// Register display_message tool
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "display_message",
		Description: "Display a text message on the LCD screen. Maximum 32 characters, automatically wraps at 16 characters.",
	}, displayTool.Execute)

	// Phase 2 tools
	// Register control_motor tool
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "control_motor",
		Description: "Control DC motor operation. Start motor with specified direction (cw/ccw) and optional duration, or stop motor.",
	}, motorTool.Execute)

	// Register configure_sensor tool
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "configure_sensor",
		Description: "Update sensor calibration parameters. Supports linear (m, b) and polynomial (coefficients array) calibration types.",
	}, sensorTool.ExecuteConfigureSensor)

	// Register list_devices tool
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "list_devices",
		Description: "Enumerate all available devices (LEDs, sensors, motors, LCD) with optional filtering by device type and location.",
	}, devicesTool.ExecuteListDevices)

	// Register get_device_status tool
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "get_device_status",
		Description: "Get detailed state and metadata for a specific device (LED, sensor, or motor) by ID.",
	}, devicesTool.ExecuteGetDeviceStatus)

	// Register discover_devices tool
	mcp.AddTool(s.mcpServer, &mcp.Tool{
		Name:        "discover_devices",
		Description: "Scan the network for Pico W devices using mDNS/Bonjour discovery. Returns hostnames, IP addresses, and service information.",
	}, discoveryTool.Execute)

	s.logger.Info("Registered MCP tools",
		slog.Int("tool_count", 8),
	)

	return nil
}

// registerResources registers all MCP resources and templates with the server
func (s *Server) registerResources() error {
	// 1. Register static API structure resource
	// URI: api://structure
	s.mcpServer.AddResource(&mcp.Resource{
		URI:         s.apiResource.URI(),
		Name:        s.apiResource.Name(),
		Description: s.apiResource.Description(),
		MIMEType:    s.apiResource.MimeType(),
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		deviceName := s.getDefaultDeviceName()

		content, err := s.apiResource.Read(ctx, deviceName)
		if err != nil {
			return nil, err
		}

		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      req.Params.URI,
					MIMEType: s.apiResource.MimeType(),
					Text:     content,
				},
			},
		}, nil
	})

	// 2. Register device state resource template
	// URI Template: device://{type}/{id}
	// Examples: device://led/1, device://sensor/4, device://motor/1
	s.mcpServer.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "device://{type}/{id}",
		Name:        "Device State",
		Description: "Current state of individual device (LED, sensor, motor). URI format: device://TYPE/ID",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		deviceName := s.getDefaultDeviceName()

		content, err := s.deviceResource.Read(ctx, deviceName, req.Params.URI)
		if err != nil {
			return nil, err
		}

		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      req.Params.URI,
					MIMEType: s.deviceResource.MimeType(),
					Text:     content,
				},
			},
		}, nil
	})

	// 3. Register device list resource template
	// URI Template: devices://{type}
	// Examples: devices://leds, devices://sensors, devices://motors
	s.mcpServer.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "devices://{type}",
		Name:        "Device List",
		Description: "List of all devices of a specific type. URI format: devices://TYPE (e.g., devices://sensors)",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		deviceName := s.getDefaultDeviceName()

		content, err := s.deviceListResource.Read(ctx, deviceName, req.Params.URI)
		if err != nil {
			return nil, err
		}

		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      req.Params.URI,
					MIMEType: s.deviceListResource.MimeType(),
					Text:     content,
				},
			},
		}, nil
	})

	// 4. Register sensor stream resource template
	// URI Template: sensor-data://{id}/stream
	// Examples: sensor-data://4/stream, sensor-data://1/stream
	s.mcpServer.AddResourceTemplate(&mcp.ResourceTemplate{
		URITemplate: "sensor-data://{id}/stream",
		Name:        "Sensor Stream",
		Description: "Real-time sensor data stream with subscription support. URI format: sensor-data://ID/stream",
		MIMEType:    "application/json",
	}, func(ctx context.Context, req *mcp.ReadResourceRequest) (*mcp.ReadResourceResult, error) {
		deviceName := s.getDefaultDeviceName()

		content, err := s.sensorStreamResource.Read(ctx, deviceName, req.Params.URI)
		if err != nil {
			return nil, err
		}

		return &mcp.ReadResourceResult{
			Contents: []*mcp.ResourceContents{
				{
					URI:      req.Params.URI,
					MIMEType: s.sensorStreamResource.MimeType(),
					Text:     content,
				},
			},
		}, nil
	})

	s.logger.Info("Registered MCP resources",
		slog.Int("static_resources", 1),
		slog.Int("resource_templates", 3),
	)

	return nil
}

// registerPrompts registers all MCP prompts with the server
func (s *Server) registerPrompts() error {
	// Register all 7 prompts

	// 1. system-status
	s.mcpServer.AddPrompt(prompts.GetSystemStatusPrompt(), func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		messages := prompts.GetSystemStatusMessages()
		return &mcp.GetPromptResult{
			Messages: messages,
		}, nil
	})

	// 2. lights-out
	s.mcpServer.AddPrompt(prompts.GetLightsOutPrompt(), func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		messages := prompts.GetLightsOutMessages()
		return &mcp.GetPromptResult{
			Messages: messages,
		}, nil
	})

	// 3. sensor-report
	s.mcpServer.AddPrompt(prompts.GetSensorReportPrompt(), func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		sensorType := ""
		location := ""
		if req.Params.Arguments != nil {
			sensorType = req.Params.Arguments["sensor_type"]
			location = req.Params.Arguments["location"]
		}
		messages := prompts.GetSensorReportMessages(sensorType, location)
		return &mcp.GetPromptResult{
			Messages: messages,
		}, nil
	})

	// 4. calibrate-sensor
	s.mcpServer.AddPrompt(prompts.GetCalibrateSensorPrompt(), func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		sensorID := ""
		if req.Params.Arguments != nil {
			sensorID = req.Params.Arguments["sensor_id"]
		}
		messages := prompts.GetCalibrateSensorMessages(sensorID)
		return &mcp.GetPromptResult{
			Messages: messages,
		}, nil
	})

	// 5. emergency-shutdown
	s.mcpServer.AddPrompt(prompts.GetEmergencyShutdownPrompt(), func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		messages := prompts.GetEmergencyShutdownMessages()
		return &mcp.GetPromptResult{
			Messages: messages,
		}, nil
	})

	// 6. monitor-sensor
	s.mcpServer.AddPrompt(prompts.GetMonitorSensorPrompt(), func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		sensorID := ""
		threshold := ""
		if req.Params.Arguments != nil {
			sensorID = req.Params.Arguments["sensor_id"]
			threshold = req.Params.Arguments["threshold"]
		}
		messages := prompts.GetMonitorSensorMessages(sensorID, threshold)
		return &mcp.GetPromptResult{
			Messages: messages,
		}, nil
	})

	// 7. device-inventory
	s.mcpServer.AddPrompt(prompts.GetDeviceInventoryPrompt(), func(ctx context.Context, req *mcp.GetPromptRequest) (*mcp.GetPromptResult, error) {
		messages := prompts.GetDeviceInventoryMessages()
		return &mcp.GetPromptResult{
			Messages: messages,
		}, nil
	})

	s.logger.Info("Registered MCP prompts",
		slog.Int("prompt_count", 7),
	)

	return nil
}

// getDefaultDeviceName returns the first configured device name
// Used when a resource doesn't specify which device to query
func (s *Server) getDefaultDeviceName() string {
	devices := s.restClient.GetDevices()
	if len(devices) > 0 {
		return devices[0]
	}
	return ""
}

// Run starts the MCP server
func (s *Server) Run(ctx context.Context) error {
	s.logger.Info("MCP server starting")

	// Discover devices if enabled
	if s.config.Server.Discovery.Enabled {
		if err := s.restClient.DiscoverDevices(ctx); err != nil {
			s.logger.Warn("Device discovery failed", slog.Any("error", err))
			// Continue anyway - static devices may still work
		}
	}

	// Log configured devices
	devices := s.restClient.GetDevices()
	s.logger.Info("Configured devices",
		slog.Int("count", len(devices)),
		slog.Any("devices", devices),
	)

	// Setup cleanup for sensor stream subscriptions
	defer func() {
		s.logger.Info("Shutting down sensor stream subscriptions")
		s.sensorStreamResource.StopAll()
	}()

	// Run the MCP server with stdio transport
	s.logger.Info("Starting MCP server with stdio transport")
	if err := s.mcpServer.Run(ctx, &mcp.StdioTransport{}); err != nil {
		return fmt.Errorf("MCP server failed: %w", err)
	}

	return nil
}

# CLAUDE.md

This file provides guidance to Claude Code (claude.ai/code) when working with code in this repository.

## Project overview

This is a Model Context Protocol (MCP) server written in Go that wraps a HATEOAS REST API running on Raspberry Pi Pico W devices. The server enables Claude Desktop to natively control IoT devices (LEDs, sensors, motors, LCD displays) through structured tool calls.

**Key architecture concepts:**

- **HATEOAS-driven**: The REST API uses Hypermedia as the Engine of Application State. All API responses include `_links` sections that describe available operations. Parse these links to discover device capabilities dynamically.
- **Workflow-oriented tools**: Tools are designed around user intent (e.g., `control_lighting`) not 1:1 endpoint mapping. One tool may aggregate multiple API calls.
- **Multi-device support**: The server manages multiple Pico W devices simultaneously, referenced by name in configuration.
- **State via resources**: Device state is exposed as MCP resources with TTL-based caching and subscription support.

## Build and run commands

```bash
# Build the server
go build -o geekhouse-mcp ./cmd/server

# Run with default config (config.yaml)
go run ./cmd/server

# Run with specific config
go run ./cmd/server --config /path/to/config.yaml

# Test all packages
go test ./...

# Install dependencies
go mod download

# Update dependencies to latest
go get -u ./...
```

## Configuration

The server requires a YAML configuration file (default: `config.yaml`). See `config/config.example.yaml` for a complete example.

**Critical configuration sections:**

- `server.devices[]`: List of Pico W devices (static IP or mDNS discovery)
- `server.discovery.enabled`: Enable/disable mDNS auto-discovery
- `server.cache.*_ttl_seconds`: Cache durations for different resource types
- `logging.level`: "debug", "info", "warn", "error"
- `logging.format`: "json" or "console"

**Device configuration patterns:**

```yaml
# Static IP (most common during development)
devices:
  - name: "living_room"
    host: "192.168.1.130"
    port: 80
    tls: false

# mDNS discovery (future)
devices:
  - name: "bedroom"
    discover: true
    hostname: "pico-bedroom"
```

## Code architecture

### Package structure

- `cmd/server/` - Entry point, CLI flag parsing, logger initialization
- `internal/mcp/` - MCP server implementation, tool/resource/prompt registration
- `internal/mcp/tools/` - Tool handlers (lighting, sensors, motors, display, discovery)
- `internal/mcp/resources/` - Resource providers (device state, API structure, sensor streams)
- `internal/mcp/prompts/` - Prompt templates (system-status, lights-out, etc.)
- `internal/rest/` - REST API client with retry logic and HATEOAS parsing
- `internal/models/` - Data structures for devices, API responses, config
- `internal/config/` - Configuration loading and validation
- `config/` - Example configuration files
- `docs/` - Documentation

### Key interfaces and patterns

**REST client pattern:**

The `rest.Client` is the central abstraction for communicating with Pico W devices. It handles:

- Device connection management (stored in `devices` map)
- Retryable HTTP requests (using `hashicorp/go-retryablehttp`)
- JSON serialization/deserialization
- HATEOAS link parsing (future)

**Tool implementation pattern:**

Each tool should:

1. Accept parameters that express user intent (not raw endpoint paths)
1. Map to one or more REST API calls via `rest.Client`
1. Parse HATEOAS `_links` to discover available operations
1. Aggregate results across multiple devices if needed (e.g., "turn off all yellow lights")
1. Return structured responses with metadata

**Resource implementation pattern:**

Resources provide queryable device state:

- Use TTL-based caching to avoid hammering the Pico W
- Support subscriptions for real-time updates (sensors)
- Include HATEOAS links in responses for discoverability

## Development status

**Current implementation (Phase 1 - Partial):**

- Basic project structure
- Configuration system (YAML loading, validation)
- REST client with retry logic
- Static device connections
- Tool implementations: `control_lighting`, `read_sensors`, `display_message` (partial)
- Logger using `log/slog`

**Not yet implemented:**

- MCP server stdio transport integration (SDK imports pending)
- Motor control tools
- Sensor configuration tools
- Device listing/status tools
- mDNS device discovery
- Resources and subscriptions
- Prompts
- HATEOAS link parsing (client has basic structure but not used)

See `MCP_IMPLEMENTATION_PLAN.md` for complete architecture and roadmap.

## REST API structure

The Raspberry Pi Pico W exposes a HATEOAS REST API. All responses include `_links` for navigation.

**Endpoint patterns:**

- `/` - Root with welcome message and discovery links
- `/leds` - List all LEDs
- `/leds/{id}/on` - Turn LED on (POST)
- `/leds/{id}/off` - Turn LED off (POST)
- `/leds/{id}/toggle` - Toggle LED (POST)
- `/sensors` - List all sensors
- `/sensors/{id}/value` - Read sensor (returns raw + calibrated)
- `/sensors/{id}/config` - Get/update calibration (GET/POST)
- `/motors/{id}/on?direction={cw|ccw}&seconds={dur}` - Run motor (POST)
- `/motors/{id}/off` - Stop motor (POST)
- `/lcd` - Display text (POST with JSON body, max 32 chars)

**Filtering:**

- `/leds/filter?color={color}&location={location}`
- `/sensors/filter?type={type}&location={location}`
- `/motors/filter?type={type}&location={location}`

## Tool design philosophy

**Important:** Tools should be workflow-oriented, not endpoint-oriented.

**Good tool design:**

```go
// Expresses user intent: "control lighting"
// Handles filtering, batch operations, single device
tool("control_lighting", params{
    action: "on|off|toggle",
    led_id: "optional specific LED",
    filter_color: "optional color filter",
    filter_location: "optional location filter"
})
```

**Poor tool design:**

```go
// 1:1 endpoint mapping - requires Claude to know API structure
tool("post_leds_id_on", params{device_id, led_id})
tool("post_leds_id_off", params{device_id, led_id})
// etc...
```

**Design principles:**

1. **Semantic abstraction**: Tools express what the user wants, not how the API works
1. **Aggregation**: One tool can make multiple API calls (e.g., turn off all lights)
1. **Filtering**: Support filtering by attributes (color, location, type) not just ID
1. **Batch operations**: Enable operations across multiple devices/components
1. **HATEOAS leverage**: Parse `_links` to discover capabilities at runtime

## Testing against real devices

To test with actual Pico W hardware:

1. Ensure Pico W is running the Geekhouse IoT firmware (MicroPython)
1. Connect Pico W to same network as development machine
1. Note the IP address (shown on device boot or from router DHCP table)
1. Update `config.yaml` with device IP:

   ```yaml
   server:
     devices:
       - name: "test_device"
         host: "192.168.1.130"  # Your Pico W IP
         port: 80
   ```

1. Run the server: `go run ./cmd/server --config config.yaml`
1. Configure Claude Desktop to connect (see README.md)

**Testing without hardware:**

- Mock the `rest.Client` interface in tests
- Use a local HTTP server that returns HATEOAS responses
- Test configuration validation and error handling paths

## Dependencies

This project follows the principle: **prefer Go standard library over third-party dependencies**.

**Current dependencies:**

- `gopkg.in/yaml.v3` - YAML parsing (no stdlib equivalent for v3 spec)
- `github.com/hashicorp/go-retryablehttp` - Robust HTTP with automatic retries (critical for unreliable IoT devices)

**Explicitly avoided:**

- Third-party logging libraries (use `log/slog` from Go 1.21+)
- HTTP frameworks (use `net/http`)
- JSON libraries (use `encoding/json`)

**Future dependencies (Phase 2+):**

- `github.com/grandcat/zeroconf` or similar for mDNS discovery
- Official MCP Go SDK (when imports are finalized)

## Common development tasks

**Adding a new tool:**

1. Create handler in `internal/mcp/tools/{category}.go`
1. Implement tool logic using `rest.Client` methods
1. Parse parameters, validate, call Pico W API
1. Register tool in `internal/mcp/server.go` (TODO: registration code pending)
1. Update README.md tool list

**Adding a new device type:**

1. Add struct to `internal/models/devices.go`
1. Implement HATEOAS link parsing if needed
1. Create tool handlers in `internal/mcp/tools/`
1. Add resource provider in `internal/mcp/resources/` if device has state

**Modifying configuration schema:**

1. Update structs in `internal/config/loader.go`
1. Update validation in `Config.Validate()`
1. Update `config/config.example.yaml`
1. Document changes in README.md

## Logging

This project uses Go's standard library `log/slog` for structured logging. Do not add external logging dependencies.

**Log levels:**

- `Debug` - Detailed diagnostic info (API calls, cache hits/misses)
- `Info` - Normal operation messages (device connected, tool called)
- `Warn` - Non-fatal issues (discovery failed, cache expired)
- `Error` - Errors requiring attention (API call failed, device unreachable)

**Logging pattern:**

```go
logger.Info("Device connected",
    slog.String("name", deviceName),
    slog.String("url", baseURL),
)

logger.Error("Failed to call API",
    slog.String("device", deviceName),
    slog.String("endpoint", path),
    slog.Any("error", err),
)
```

## Related documentation

- `README.md` - User-facing setup and usage guide
- `MCP_IMPLEMENTATION_PLAN.md` - Complete architecture, design decisions, implementation phases
- `config/config.example.yaml` - Configuration reference with comments
- [Model Context Protocol Specification](https://modelcontextprotocol.io)
- [Geekhouse IoT Firmware](https://github.com/pavelanni/geekhouse)

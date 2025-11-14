# Geekhouse IoT MCP Server

A Model Context Protocol (MCP) server for controlling Geekhouse IoT devices running on Raspberry Pi Pico W.

This MCP server provides Claude with native tools to control LEDs, read sensors, manage motors, and display messages on LCD screens through a HATEOAS REST API.

## Features

- **8 MCP tools** for workflow-oriented device control (LEDs, sensors, motors, LCD, discovery)
- **4 MCP resources** for queryable device state via `@` mentions
- **7 MCP prompts** for common task workflows and quick operations
- **Dynamic device discovery** via mDNS/Bonjour
- **Real-time sensor monitoring** with MCP resource subscriptions and TTL-based caching
- **Multi-device support** for managing multiple Pico W units
- **HATEOAS REST API** integration with automatic capability discovery

## Installation

### Prerequisites

- Go 1.21 or later
- Raspberry Pi Pico W running Geekhouse IoT firmware
- Claude Desktop (for MCP integration)

### Build from source

```bash
git clone https://github.com/pavelanni/geekhouse-mcp.git
cd geekhouse-mcp
make build
```

The Makefile automatically embeds version information from Git (tags, commit, build date) into the binary.

**Alternative build methods:**

```bash
# Build with make (recommended)
make build

# Build without version info (development)
make build-dev

# Or use go directly
go build -o geekhouse-mcp ./cmd/server
```

### Install dependencies

```bash
make deps
# or
go mod download
```

## Configuration

Create a `config.yaml` file:

```yaml
server:
  discovery:
    enabled: true
    service_name: "_iot._tcp"
    timeout_seconds: 5

  devices:
    - name: "living_room"
      host: "192.168.1.130"
      port: 80

  cache:
    device_ttl_seconds: 30
    sensor_ttl_seconds: 5

logging:
  level: "info"
  format: "json"
```

See `config/config.example.yaml` for complete configuration options.

## Usage

### Check version

```bash
./build/geekhouse-mcp --version
```

Output:
```
Geekhouse IoT MCP Server
Version:    v1.0.0
Commit:     a1b2c3d
Build Date: 2025-11-14_19:13:26_UTC
```

### Claude Desktop integration

Add to your `claude_desktop_config.json`:

```json
{
  "mcpServers": {
    "geekhouse": {
      "command": "/path/to/geekhouse-mcp",
      "args": ["--config", "/path/to/config.yaml"]
    }
  }
}
```

Restart Claude Desktop and the tools will appear automatically.

### Available tools

- `control_lighting` - Turn LEDs on/off/toggle
- `read_sensors` - Read sensor values with filtering
- `control_motor` - Operate DC motors
- `display_message` - Show text on LCD
- `configure_sensor` - Update sensor calibration
- `list_devices` - Enumerate available devices
- `get_device_status` - Get device state
- `discover_devices` - Scan network for Pico W devices

### Available resources

MCP resources provide queryable device state that you can reference using `@` mentions in Claude Code:

- `@api://structure` - Complete HATEOAS API structure with all endpoints and navigation links
- `@device://led/{id}` - Individual LED state (e.g., `@device://led/1`)
- `@device://sensor/{id}` - Individual sensor state (e.g., `@device://sensor/4`)
- `@device://motor/{id}` - Individual motor state (e.g., `@device://motor/1`)
- `@devices://leds` - List all LED devices with metadata
- `@devices://sensors` - List all sensor devices with metadata
- `@devices://motors` - List all motor devices with metadata
- `@sensor-data://{id}/stream` - Real-time sensor data stream (e.g., `@sensor-data://4/stream`)

**Example usage in Claude Code:**

```
Show me the API structure: @api://structure
What sensors are available? @devices://sensors
What's the current temperature? @device://sensor/4
```

Resources include HATEOAS `_links` sections showing available operations and related endpoints. TTL-based caching ensures efficient performance while maintaining fresh data.

### Available prompts

MCP prompts provide pre-configured workflows for common tasks. Access them via the prompts menu in Claude Desktop or Claude Code:

- `system-status` - Get comprehensive status report of all devices and sensors
- `lights-out` - Turn off all lights in the system
- `sensor-report` - Generate formatted report of all sensor readings (optional: filter by type/location)
- `calibrate-sensor` - Guide through sensor calibration process (requires: sensor_id)
- `emergency-shutdown` - Execute safe shutdown sequence for all devices
- `monitor-sensor` - Set up real-time monitoring of a sensor (requires: sensor_id, optional: threshold)
- `device-inventory` - List all available devices with capabilities

**Example usage:**

In Claude Code, prompts help automate common workflows without having to describe the full sequence of operations manually.

## Development

### Project structure

```
geekhouse-mcp/
├── cmd/server/          # Entry point
├── internal/
│   ├── mcp/             # MCP server implementation
│   │   ├── tools/       # Tool handlers
│   │   ├── resources/   # Resource providers
│   │   └── prompts/     # Prompt templates
│   ├── rest/            # REST API client
│   ├── models/          # Data structures
│   └── config/          # Configuration loading
├── config/              # Example configs
└── docs/                # Documentation
```

### Running locally

```bash
# Run with make
make run

# Or with go directly
go run ./cmd/server --config config.yaml

# Or run the built binary
./build/geekhouse-mcp --config config.yaml
```

### Testing

```bash
make test
# or
go test ./...
```

### Makefile targets

```bash
make build      # Build with version info (recommended)
make build-dev  # Build without version info
make clean      # Remove build artifacts
make test       # Run tests
make deps       # Download dependencies
make install    # Install to $GOPATH/bin
make version    # Show version info to be embedded
make run        # Run in development mode
make all        # Clean, deps, build
make help       # Show all available targets
```

## Architecture

See [MCP_IMPLEMENTATION_PLAN.md](../MCP_IMPLEMENTATION_PLAN.md) for detailed architecture and design decisions.

## License

MIT License - see LICENSE file for details

## Contributing

Contributions welcome! Please open an issue or pull request.

## Related projects

- [Geekhouse IoT](https://github.com/pavelanni/geekhouse) - The MicroPython firmware for Pico W
- [Model Context Protocol](https://modelcontextprotocol.io) - MCP specification
- [Official Go SDK](https://github.com/modelcontextprotocol/go-sdk) - MCP Go SDK

# Geekhouse IoT MCP Server

A Model Context Protocol (MCP) server for controlling Geekhouse IoT devices running on Raspberry Pi Pico W.

This MCP server provides Claude with native tools to control LEDs, read sensors, manage motors, and display messages on LCD screens through a HATEOAS REST API.

## Features

- **Dynamic device discovery** via mDNS/Bonjour
- **Workflow-oriented tools** for natural device control
- **Real-time sensor monitoring** with MCP resource subscriptions
- **Common task prompts** for quick operations
- **Multi-device support** for managing multiple Pico W units
- **Local and remote access** with configurable authentication

## Installation

### Prerequisites

- Go 1.21 or later
- Raspberry Pi Pico W running Geekhouse IoT firmware
- Claude Desktop (for MCP integration)

### Build from source

```bash
git clone https://github.com/pavelanni/geekhouse-mcp.git
cd geekhouse-mcp
go build -o geekhouse-mcp ./cmd/server
```

### Install dependencies

```bash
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

### Available prompts

- `/system-status` - Comprehensive device status report
- `/lights-out` - Turn off all LEDs
- `/sensor-report` - Formatted sensor readings
- `/calibrate-sensor` - Guided calibration workflow
- `/emergency-shutdown` - Safe shutdown all devices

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
go run ./cmd/server --config config.yaml
```

### Testing

```bash
go test ./...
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

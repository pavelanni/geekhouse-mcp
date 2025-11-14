# Geekhouse IoT MCP Server - Setup Guide

This guide walks you through setting up the Geekhouse IoT MCP Server for use with Claude Desktop.

## Prerequisites

1. **Go 1.21 or later**

   Check your Go version:

   ```bash
   go version
   ```

   If you need to install or upgrade Go, visit [golang.org/dl](https://golang.org/dl)

1. **Claude Desktop**

   Download from [claude.ai/download](https://claude.ai/download)

1. **Raspberry Pi Pico W with Geekhouse IoT firmware**

   Your Pico W should be running the Geekhouse IoT server. See the main [Geekhouse repository](https://github.com/pavelanni/geekhouse) for firmware setup.

## Installation

### Option 1: Build from source

1. Clone the repository:

   ```bash
   git clone https://github.com/pavelanni/geekhouse-mcp.git
   cd geekhouse-mcp
   ```

1. Build the binary:

   ```bash
   go build -o geekhouse-mcp ./cmd/server
   ```

1. The binary will be created in the current directory

### Option 2: Install with go install

```bash
go install github.com/pavelanni/geekhouse-mcp/cmd/server@latest
```

The binary will be installed to `$GOPATH/bin/server` (or `$HOME/go/bin/server` by default).

## Configuration

1. Create a configuration file:

   ```bash
   cp config/config.example.yaml config.yaml
   ```

1. Edit `config.yaml` with your device settings:

   ```yaml
   server:
     discovery:
       enabled: true
       service_name: "_iot._tcp"
       timeout_seconds: 5

     devices:
       - name: "living_room"
         host: "192.168.1.130"  # Your Pico W IP address
         port: 80

   logging:
     level: "info"
     format: "json"
   ```

1. Find your Pico W IP address:

   - Check your router's DHCP client list
   - Or connect to Pico W via serial console and look for the IP in startup messages

## Claude Desktop integration

1. Locate your Claude Desktop config file:

   - **macOS**: `~/Library/Application Support/Claude/claude_desktop_config.json`
   - **Windows**: `%APPDATA%\Claude\claude_desktop_config.json`
   - **Linux**: `~/.config/Claude/claude_desktop_config.json`

1. Edit the config file to add the MCP server:

   ```json
   {
     "mcpServers": {
       "geekhouse": {
         "command": "/absolute/path/to/geekhouse-mcp",
         "args": ["--config", "/absolute/path/to/config.yaml"]
       }
     }
   }
   ```

   **Important**: Use absolute paths, not relative paths or `~`

1. Restart Claude Desktop

1. Verify the server is connected:

   - Open Claude Desktop
   - Look for a connection indicator or tool icon
   - Try asking: "What IoT devices are available?"

## Testing the connection

1. Start by listing devices:

   ```
   List all available IoT devices
   ```

1. Control an LED:

   ```
   Turn on the yellow light in the living room
   ```

1. Read a sensor:

   ```
   What's the current temperature?
   ```

1. Display a message:

   ```
   Display "Hello World" on the LCD
   ```

## Troubleshooting

### MCP server not connecting

1. Check Claude Desktop logs:

   - **macOS**: `~/Library/Logs/Claude/`
   - **Windows**: `%APPDATA%\Claude\logs\`
   - **Linux**: `~/.config/Claude/logs/`

1. Verify the binary path is correct:

   ```bash
   ls -l /path/to/geekhouse-mcp
   ```

1. Test the server manually:

   ```bash
   /path/to/geekhouse-mcp --config /path/to/config.yaml
   ```

### Cannot connect to Pico W

1. Verify Pico W is on the network:

   ```bash
   ping 192.168.1.130
   ```

1. Test the REST API directly:

   ```bash
   curl http://192.168.1.130/
   ```

1. Check that both devices are on the same network

1. Verify no firewall is blocking port 80

### Tools not appearing in Claude

1. Ensure Claude Desktop was restarted after config changes

1. Check the MCP server logs for errors

1. Verify the config.yaml is valid YAML:

   ```bash
   # Install yamllint if needed
   pip install yamllint
   yamllint config.yaml
   ```

## Advanced configuration

### Multiple devices

To control multiple Pico W devices:

```yaml
server:
  devices:
    - name: "living_room"
      host: "192.168.1.130"
      port: 80
    - name: "bedroom"
      host: "192.168.1.131"
      port: 80
```

### Dynamic discovery

Enable mDNS discovery (Phase 2 feature):

```yaml
server:
  discovery:
    enabled: true
    service_name: "_iot._tcp"
  devices:
    - name: "auto_device"
      discover: true
      hostname: "pico-living-room"
```

### Logging configuration

Adjust logging for debugging:

```yaml
logging:
  level: "debug"     # debug, info, warn, error
  format: "console"  # console or json
```

## Next steps

- Read the [MCP Implementation Plan](../../MCP_IMPLEMENTATION_PLAN.md) for architecture details
- Check the [API documentation](../../README.md) for available tools
- Explore the example prompts and workflows

## Getting help

- Report issues: [GitHub Issues](https://github.com/pavelanni/geekhouse-mcp/issues)
- Main project: [Geekhouse IoT](https://github.com/pavelanni/geekhouse)
- MCP documentation: [modelcontextprotocol.io](https://modelcontextprotocol.io)

package tools

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/grandcat/zeroconf"
	"github.com/modelcontextprotocol/go-sdk/mcp"
)

// DiscoveryTool handles mDNS device discovery operations
type DiscoveryTool struct {
	logger *slog.Logger
}

// NewDiscoveryTool creates a new discovery tool
func NewDiscoveryTool(logger *slog.Logger) *DiscoveryTool {
	return &DiscoveryTool{
		logger: logger,
	}
}

// DiscoverDevicesInput defines the input parameters for the discover_devices tool
type DiscoverDevicesInput struct {
	TimeoutSeconds *int `json:"timeout_seconds,omitempty" jsonschema:"Discovery timeout in seconds (default: 5)"`
}

// DiscoveredDevice represents a device found via mDNS
type DiscoveredDevice struct {
	Hostname string   `json:"hostname" jsonschema:"Device hostname"`
	IPAddrs  []string `json:"ip_addresses" jsonschema:"IP addresses"`
	Port     int      `json:"port" jsonschema:"Port number"`
	Service  string   `json:"service" jsonschema:"Service type"`
	TXTInfo  []string `json:"txt_info,omitempty" jsonschema:"TXT record information"`
}

// DiscoverDevicesOutput defines the output of the discover_devices tool
type DiscoverDevicesOutput struct {
	Success      bool               `json:"success" jsonschema:"Whether the operation succeeded"`
	Message      string             `json:"message" jsonschema:"Human-readable result message"`
	DeviceCount  int                `json:"device_count" jsonschema:"Number of devices discovered"`
	Devices      []DiscoveredDevice `json:"devices" jsonschema:"List of discovered devices"`
	TimeoutSecs  int                `json:"timeout_seconds" jsonschema:"Timeout used for discovery"`
}

// Execute performs mDNS device discovery
func (t *DiscoveryTool) Execute(
	ctx context.Context,
	req *mcp.CallToolRequest,
	input DiscoverDevicesInput,
) (*mcp.CallToolResult, DiscoverDevicesOutput, error) {
	// Default timeout to 5 seconds
	timeout := 5
	if input.TimeoutSeconds != nil && *input.TimeoutSeconds > 0 {
		timeout = *input.TimeoutSeconds
	}

	t.logger.Info("Executing discover_devices",
		slog.Int("timeout_seconds", timeout),
	)

	// Create resolver
	resolver, err := zeroconf.NewResolver(nil)
	if err != nil {
		t.logger.Error("Failed to create mDNS resolver", slog.Any("error", err))
		return nil, DiscoverDevicesOutput{
			Success: false,
			Message: fmt.Sprintf("Failed to create mDNS resolver: %v", err),
		}, nil
	}

	// Channel to receive discovery results
	entries := make(chan *zeroconf.ServiceEntry)
	devices := []DiscoveredDevice{}

	// Start discovery in background
	go func() {
		for entry := range entries {
			device := DiscoveredDevice{
				Hostname: entry.HostName,
				IPAddrs:  make([]string, 0, len(entry.AddrIPv4)+len(entry.AddrIPv6)),
				Port:     entry.Port,
				Service:  entry.Service,
				TXTInfo:  entry.Text,
			}

			// Add IPv4 addresses
			for _, ipv4 := range entry.AddrIPv4 {
				device.IPAddrs = append(device.IPAddrs, ipv4.String())
			}

			// Add IPv6 addresses
			for _, ipv6 := range entry.AddrIPv6 {
				device.IPAddrs = append(device.IPAddrs, ipv6.String())
			}

			devices = append(devices, device)

			t.logger.Info("Discovered device",
				slog.String("hostname", entry.HostName),
				slog.Int("port", entry.Port),
				slog.Any("ips", device.IPAddrs),
			)
		}
	}()

	// Browse for IoT devices
	// Service type: _iot._tcp (as defined in implementation plan)
	discoveryCtx, cancel := context.WithTimeout(ctx, time.Duration(timeout)*time.Second)
	defer cancel()

	err = resolver.Browse(discoveryCtx, "_iot._tcp", "local.", entries)
	if err != nil {
		t.logger.Error("Failed to browse for devices", slog.Any("error", err))
		return nil, DiscoverDevicesOutput{
			Success: false,
			Message: fmt.Sprintf("mDNS discovery failed: %v", err),
		}, nil
	}

	// Wait for discovery to complete
	<-discoveryCtx.Done()
	close(entries)

	// Even if we found no devices, the operation succeeded
	return nil, DiscoverDevicesOutput{
		Success:     true,
		Message:     fmt.Sprintf("Discovery complete: found %d device(s)", len(devices)),
		DeviceCount: len(devices),
		Devices:     devices,
		TimeoutSecs: timeout,
	}, nil
}

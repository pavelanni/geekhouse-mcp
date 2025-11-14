# Data collection architecture and design

## Overview

This document describes the architecture for implementing scientific data collection in the Geekhouse
IoT MCP Server. The design separates the control plane (natural language commands via Claude) from
the data plane (efficient background data collection).

## Design principles

1. **Control via LLM, execution without LLM** - Claude sets up collection, but actual data loop runs
   independently in MCP server
1. **Direct file system access** - MCP server writes directly to files, no round-trip through Claude
1. **Start simple, upgrade later** - Begin with REST API polling, add MQTT for better performance
1. **Standard formats** - CSV, JSON output for compatibility with analysis tools
1. **Reliable operation** - Handle errors, reconnection, data buffering gracefully

## Architecture options

### Phase 5A: REST API polling with direct file writing

**Components:**

```
┌───────────────┐
│ Claude Desktop│  "Start collecting sensor 3 every 1 second to temp.csv"
└───────┬───────┘
        │ MCP tool call: start_data_collection(...)
        ↓
┌───────────────────────────────────────┐
│ MCP Server (geekhouse-mcp)            │
│                                       │
│  ┌─────────────────────────────────┐ │
│  │ Background Goroutine             │ │
│  │                                  │ │
│  │ for {                            │ │
│  │   value = REST.ReadSensor()     │ │  ← Poll every interval
│  │   file.Write(timestamp, value)  │ │  ← Direct file write
│  │   sleep(interval)                │ │
│  │ }                                │ │
│  └─────────────────────────────────┘ │
└───────────────┬───────────────────────┘
                │ HTTP GET every interval
                ↓
        ┌───────────────┐
        │  Pico W       │
        │  REST API     │
        └───────────────┘
```

**Advantages:**
- Simple implementation
- Works with existing Pico W firmware (no changes needed)
- Direct file writing is efficient
- Easy to understand and debug

**Limitations:**
- Polling overhead (HTTP request per reading)
- Single consumer (only MCP server)
- Latency from polling interval

### Phase 5B: MQTT pub/sub with multiple consumers

**Components:**

```
┌───────────────┐
│ Claude Desktop│  "Start collecting sensor 3 every 1 second to temp.csv"
└───────┬───────┘
        │ MCP tool call: start_data_collection(...)
        ↓
┌────────────────────────────────────────────┐
│ MCP Server (geekhouse-mcp)                 │
│                                            │
│  Subscribes to: geekhouse/+/sensors/+/value│
│                                            │
│  ┌──────────────────────────────────────┐ │
│  │ MQTT Message Handler                  │ │
│  │                                       │ │
│  │ onMessage(topic, payload) {           │ │
│  │   if (activeCollection) {             │ │
│  │     file.Write(timestamp, value)      │ │  ← Direct file write
│  │   }                                   │ │
│  │   updateResourceSubscriptions()       │ │
│  │ }                                     │ │
│  └──────────────────────────────────────┘ │
└─────────────────┬──────────────────────────┘
                  │ subscribe
                  ↓
         ┌────────────────┐
         │  MQTT Broker   │  (mosquitto)
         │  (pub/sub bus) │
         └────────┬───────┘
                  │ publish every interval
                  ↑
         ┌────────┴───────┐
         │  Pico W        │  MQTT client publishes sensor readings
         │  MQTT Publisher│
         └────────────────┘
```

**Multiple consumers possible:**

```
                 ┌─────────────┐
                 │ MQTT Broker │
                 └──────┬──────┘
                        │
        ┌───────────────┼───────────────┬──────────────┐
        ↓               ↓               ↓              ↓
   ┌─────────┐    ┌─────────┐    ┌──────────┐   ┌─────────┐
   │   MCP   │    │ Grafana │    │  Custom  │   │InfluxDB │
   │ Server  │    │Dashboard│    │  Script  │   │ Logger  │
   └─────────┘    └─────────┘    └──────────┘   └─────────┘
```

**Advantages:**
- Push-based (real-time, lower latency)
- Multiple consumers can subscribe simultaneously
- Lower load on Pico W (publish once, many listeners)
- Standard protocol (MQTT) with rich ecosystem
- Better for research scenarios

**Changes needed:**
- Pico W firmware: add MQTT publishing
- MCP server: add MQTT client library
- Infrastructure: run MQTT broker (mosquitto is lightweight)

## Tool specifications

### Tool: start_data_collection

**Purpose**: Begin continuous data collection from sensor(s) to file

**Parameters:**

```yaml
sensor_id:
  type: string
  required: true
  description: Sensor identifier (e.g., "3", "temp_roof")

interval_seconds:
  type: number
  required: true
  description: Sampling interval in seconds (e.g., 1.0 for 1 Hz)

output_file:
  type: string
  required: true
  description: Output file path (e.g., "sensor3_temp.csv")

duration_seconds:
  type: number
  required: false
  description: Collection duration in seconds (0 or omitted = indefinite)

format:
  type: string
  required: false
  default: "csv"
  enum: ["csv", "json", "jsonl"]
  description: Output format

columns:
  type: array
  required: false
  default: ["timestamp", "value"]
  description: Columns to include (csv only)

buffer_size:
  type: number
  required: false
  default: 100
  description: Number of readings to buffer before flush
```

**Returns:**

```json
{
  "success": true,
  "collection_id": "col_abc123",
  "message": "Data collection started",
  "details": {
    "sensor_id": "3",
    "interval_seconds": 1.0,
    "output_file": "sensor3_temp.csv",
    "format": "csv",
    "started_at": "2025-11-10T15:30:00Z"
  }
}
```

**Implementation (Phase 5A - REST polling):**

```go
package tools

import (
    "context"
    "encoding/csv"
    "encoding/json"
    "fmt"
    "os"
    "sync"
    "time"
)

type DataCollectionTask struct {
    ID              string
    SensorID        string
    Interval        time.Duration
    Duration        time.Duration
    OutputFile      string
    Format          string
    Columns         []string
    BufferSize      int

    file            *os.File
    csvWriter       *csv.Writer
    jsonEncoder     *json.Encoder
    ctx             context.Context
    cancel          context.CancelFunc
    recordsWritten  int64
    startTime       time.Time
    lastError       error
}

type DataCollectionManager struct {
    restClient      *rest.Client
    tasks           map[string]*DataCollectionTask
    mu              sync.RWMutex
}

func (m *DataCollectionManager) StartCollection(params StartCollectionParams) (*DataCollectionTask, error) {
    // Validate parameters
    if params.IntervalSeconds <= 0 {
        return nil, fmt.Errorf("interval must be positive")
    }

    // Create output file
    file, err := os.Create(params.OutputFile)
    if err != nil {
        return nil, fmt.Errorf("failed to create output file: %w", err)
    }

    // Create task
    ctx, cancel := context.WithCancel(context.Background())
    task := &DataCollectionTask{
        ID:         generateID(),
        SensorID:   params.SensorID,
        Interval:   time.Duration(params.IntervalSeconds * float64(time.Second)),
        Duration:   time.Duration(params.DurationSeconds * float64(time.Second)),
        OutputFile: params.OutputFile,
        Format:     params.Format,
        Columns:    params.Columns,
        BufferSize: params.BufferSize,
        file:       file,
        ctx:        ctx,
        cancel:     cancel,
        startTime:  time.Now(),
    }

    // Initialize writer based on format
    switch task.Format {
    case "csv":
        task.csvWriter = csv.NewWriter(file)
        // Write header
        task.csvWriter.Write(task.Columns)
        task.csvWriter.Flush()
    case "json", "jsonl":
        task.jsonEncoder = json.NewEncoder(file)
    }

    // Register task
    m.mu.Lock()
    m.tasks[task.ID] = task
    m.mu.Unlock()

    // Start background collection goroutine
    go m.runCollection(task)

    return task, nil
}

func (m *DataCollectionManager) runCollection(task *DataCollectionTask) {
    defer func() {
        // Cleanup on exit
        task.file.Sync()
        task.file.Close()
    }()

    ticker := time.NewTicker(task.Interval)
    defer ticker.Stop()

    var durationTimer *time.Timer
    if task.Duration > 0 {
        durationTimer = time.NewTimer(task.Duration)
        defer durationTimer.Stop()
    }

    buffer := make([]map[string]interface{}, 0, task.BufferSize)

    for {
        select {
        case <-ticker.C:
            // Read sensor value
            reading, err := m.restClient.ReadSensor(task.SensorID)
            if err != nil {
                task.lastError = err
                // Log error but continue (transient failures OK)
                continue
            }

            // Create record
            record := map[string]interface{}{
                "timestamp": time.Now().UTC().Format(time.RFC3339Nano),
                "value":     reading.CalibratedValue,
                "unit":      reading.Unit,
            }

            // Write based on format
            switch task.Format {
            case "csv":
                row := make([]string, len(task.Columns))
                for i, col := range task.Columns {
                    row[i] = fmt.Sprintf("%v", record[col])
                }
                task.csvWriter.Write(row)
                task.recordsWritten++

                // Flush buffer periodically
                if task.recordsWritten%int64(task.BufferSize) == 0 {
                    task.csvWriter.Flush()
                    task.file.Sync()
                }

            case "json":
                buffer = append(buffer, record)
                if len(buffer) >= task.BufferSize {
                    // Write buffered records as JSON array
                    json.NewEncoder(task.file).Encode(buffer)
                    task.file.Sync()
                    task.recordsWritten += int64(len(buffer))
                    buffer = buffer[:0]
                }

            case "jsonl":
                // JSON Lines - one record per line
                task.jsonEncoder.Encode(record)
                task.recordsWritten++
                if task.recordsWritten%int64(task.BufferSize) == 0 {
                    task.file.Sync()
                }
            }

        case <-task.ctx.Done():
            // Explicit stop requested
            return

        case <-durationTimer.C:
            // Duration elapsed
            return
        }
    }
}
```

### Tool: stop_data_collection

**Purpose**: Stop active data collection and close file

**Parameters:**

```yaml
collection_id:
  type: string
  required: true
  description: Collection ID from start_data_collection
```

**Returns:**

```json
{
  "success": true,
  "message": "Data collection stopped",
  "summary": {
    "collection_id": "col_abc123",
    "records_written": 3600,
    "duration_seconds": 3600,
    "output_file": "sensor3_temp.csv",
    "file_size_bytes": 145232
  }
}
```

**Implementation:**

```go
func (m *DataCollectionManager) StopCollection(collectionID string) (*CollectionSummary, error) {
    m.mu.Lock()
    task, exists := m.tasks[collectionID]
    if !exists {
        m.mu.Unlock()
        return nil, fmt.Errorf("collection not found: %s", collectionID)
    }
    delete(m.tasks, collectionID)
    m.mu.Unlock()

    // Signal goroutine to stop
    task.cancel()

    // Wait briefly for graceful shutdown
    time.Sleep(100 * time.Millisecond)

    // Get file info
    fileInfo, _ := os.Stat(task.OutputFile)

    summary := &CollectionSummary{
        CollectionID:    task.ID,
        RecordsWritten:  task.recordsWritten,
        DurationSeconds: time.Since(task.startTime).Seconds(),
        OutputFile:      task.OutputFile,
        FileSizeBytes:   fileInfo.Size(),
    }

    return summary, nil
}
```

### Tool: list_active_collections

**Purpose**: Show all running data collection tasks

**Parameters:** None

**Returns:**

```json
{
  "success": true,
  "active_collections": [
    {
      "collection_id": "col_abc123",
      "sensor_id": "3",
      "interval_seconds": 1.0,
      "output_file": "sensor3_temp.csv",
      "format": "csv",
      "records_written": 1850,
      "duration_seconds": 1850,
      "status": "running"
    }
  ],
  "count": 1
}
```

### Tool: analyze_collection_data

**Purpose**: Basic statistical analysis of collected data

**Parameters:**

```yaml
file_path:
  type: string
  required: true
  description: Path to data file to analyze

analysis_type:
  type: string
  required: false
  default: "summary"
  enum: ["summary", "plot", "export"]
  description: Type of analysis to perform
```

**Returns (summary):**

```json
{
  "success": true,
  "analysis": {
    "file": "sensor3_temp.csv",
    "records": 3600,
    "duration_seconds": 3600,
    "columns": ["timestamp", "value", "unit"],
    "statistics": {
      "value": {
        "count": 3600,
        "min": 22.3,
        "max": 24.1,
        "mean": 23.2,
        "std_dev": 0.4,
        "unit": "celsius"
      }
    }
  }
}
```

## MQTT integration (Phase 5B)

### MQTT topic structure

```
geekhouse/{device_name}/sensors/{sensor_id}/value
geekhouse/{device_name}/sensors/{sensor_id}/status
geekhouse/{device_name}/leds/{led_id}/state
geekhouse/{device_name}/motors/{motor_id}/state
geekhouse/{device_name}/lcd/content
geekhouse/{device_name}/system/status
```

### Message format

**Sensor value message:**

```json
{
  "sensor_id": "3",
  "type": "temperature",
  "location": "internal",
  "value": {
    "raw": 512,
    "calibrated": 23.2,
    "unit": "celsius"
  },
  "timestamp": "2025-11-10T15:30:45.123Z",
  "device": "living_room"
}
```

### Pico W firmware changes

**Add MQTT publishing to existing sensor reading code:**

```python
# config.py - Add MQTT configuration
MQTT_BROKER = "broker.local"  # Or IP address
MQTT_PORT = 1883
MQTT_CLIENT_ID = "pico-living-room"

# main.py - Initialize MQTT client
from umqtt.simple import MQTTClient
import json

mqtt = MQTTClient(MQTT_CLIENT_ID, MQTT_BROKER, port=MQTT_PORT)
mqtt.connect()

# Publish sensor reading (called periodically or on-demand)
def publish_sensor_reading(sensor):
    topic = f"geekhouse/{DEVICE_NAME}/sensors/{sensor.id}/value"

    payload = json.dumps({
        "sensor_id": sensor.id,
        "type": sensor.type,
        "location": sensor.location,
        "value": {
            "raw": sensor.read_raw(),
            "calibrated": sensor.read_calibrated(),
            "unit": sensor.unit
        },
        "timestamp": time.time(),  # Unix timestamp
        "device": DEVICE_NAME
    })

    mqtt.publish(topic, payload)

# Publish at regular intervals (e.g., every 5 seconds)
def sensor_publish_loop():
    while True:
        for sensor in sensors:
            publish_sensor_reading(sensor)
        time.sleep(5)
```

### MCP server MQTT integration

**Add MQTT client to MCP server:**

```go
import (
    mqtt "github.com/eclipse/paho.mqtt.golang"
)

type Server struct {
    restClient        *rest.Client
    mqttClient        mqtt.Client
    collectionManager *DataCollectionManager
    // ...
}

func (s *Server) initMQTT(brokerURL string) error {
    opts := mqtt.NewClientOptions()
    opts.AddBroker(brokerURL)
    opts.SetClientID("geekhouse-mcp-server")

    client := mqtt.NewClient(opts)
    if token := client.Connect(); token.Wait() && token.Error() != nil {
        return token.Error()
    }

    s.mqttClient = client

    // Subscribe to all sensor value messages
    topic := "geekhouse/+/sensors/+/value"
    client.Subscribe(topic, 0, s.handleSensorMessage)

    return nil
}

func (s *Server) handleSensorMessage(client mqtt.Client, msg mqtt.Message) {
    // Parse message
    var reading SensorReading
    json.Unmarshal(msg.Payload(), &reading)

    // Write to active collections
    s.collectionManager.ProcessReading(reading)

    // Update MCP resource subscriptions (for real-time monitoring)
    s.updateResourceSubscriptions(reading)
}
```

## File formats

### CSV format (simple, universal)

```csv
timestamp,value,unit
2025-11-10T15:30:00Z,23.2,celsius
2025-11-10T15:30:01Z,23.3,celsius
2025-11-10T15:30:02Z,23.2,celsius
```

### JSON Lines format (structured, one record per line)

```jsonl
{"timestamp":"2025-11-10T15:30:00Z","value":23.2,"unit":"celsius"}
{"timestamp":"2025-11-10T15:30:01Z","value":23.3,"unit":"celsius"}
{"timestamp":"2025-11-10T15:30:02Z","value":23.2,"unit":"celsius"}
```

### JSON array format (structured, entire array)

```json
[
  {"timestamp":"2025-11-10T15:30:00Z","value":23.2,"unit":"celsius"},
  {"timestamp":"2025-11-10T15:30:01Z","value":23.3,"unit":"celsius"},
  {"timestamp":"2025-11-10T15:30:02Z","value":23.2,"unit":"celsius"}
]
```

## Error handling

**Collection should be resilient to:**

1. **Transient network errors** - Retry sensor reads, continue collection
1. **Disk space exhaustion** - Detect and stop gracefully, notify user
1. **Pico W reboot** - Reconnect and resume (MQTT), or continue polling (REST)
1. **MCP server restart** - Save task state to allow resume (future enhancement)

**Implementation:**

```go
// Retry sensor read with exponential backoff
func (m *DataCollectionManager) readSensorWithRetry(sensorID string) (*SensorReading, error) {
    maxRetries := 3
    backoff := 1 * time.Second

    for i := 0; i < maxRetries; i++ {
        reading, err := m.restClient.ReadSensor(sensorID)
        if err == nil {
            return reading, nil
        }

        // Log error
        log.Warn("Sensor read failed, retrying",
            slog.String("sensor_id", sensorID),
            slog.Int("attempt", i+1),
            slog.Any("error", err))

        time.Sleep(backoff)
        backoff *= 2
    }

    return nil, fmt.Errorf("sensor read failed after %d retries", maxRetries)
}

// Check disk space before writing
func (m *DataCollectionManager) checkDiskSpace(path string) error {
    // Get disk usage for path
    // If available space < threshold, return error
    // Stop collection gracefully
}
```

## Testing strategy

### Unit tests

```go
func TestDataCollection_CSV(t *testing.T) {
    // Create mock REST client
    mockClient := &mockRestClient{
        readings: []SensorReading{
            {Value: 23.2, Unit: "celsius"},
            {Value: 23.3, Unit: "celsius"},
        },
    }

    // Create collection manager
    manager := NewDataCollectionManager(mockClient)

    // Start collection
    task, err := manager.StartCollection(StartCollectionParams{
        SensorID:        "3",
        IntervalSeconds: 0.1,  // Fast for testing
        DurationSeconds: 1.0,
        OutputFile:      "test.csv",
        Format:          "csv",
    })

    // Wait for completion
    time.Sleep(1.5 * time.Second)

    // Verify file contents
    data, _ := os.ReadFile("test.csv")
    assert.Contains(t, string(data), "timestamp,value,unit")
    assert.Contains(t, string(data), "23.2,celsius")
}
```

### Integration tests

```go
func TestDataCollection_RealPicoW(t *testing.T) {
    if testing.Short() {
        t.Skip("Skipping integration test")
    }

    // Connect to real Pico W
    client := rest.NewClient("http://192.168.1.130")
    manager := NewDataCollectionManager(client)

    // Collect data for 10 seconds
    task, err := manager.StartCollection(/* ... */)
    require.NoError(t, err)

    time.Sleep(10 * time.Second)

    summary, err := manager.StopCollection(task.ID)
    require.NoError(t, err)
    assert.Greater(t, summary.RecordsWritten, int64(5))
}
```

## Deployment considerations

### Configuration

```yaml
# config.yaml
data_collection:
  default_output_directory: "./data"
  max_concurrent_collections: 10
  default_buffer_size: 100
  disk_space_threshold_mb: 100

mqtt:
  enabled: false  # Phase 5A: disabled, Phase 5B: enabled
  broker_url: "tcp://localhost:1883"
  username: ""
  password_env: "MQTT_PASSWORD"
  topics:
    sensor_values: "geekhouse/+/sensors/+/value"
```

### MQTT broker setup (Phase 5B)

**Install mosquitto (Ubuntu/Debian):**

```bash
sudo apt-get install mosquitto mosquitto-clients

# Start broker
sudo systemctl start mosquitto
sudo systemctl enable mosquitto
```

**Install mosquitto (macOS):**

```bash
brew install mosquitto

# Start broker
brew services start mosquitto
```

**Test MQTT:**

```bash
# Subscribe to all topics
mosquitto_sub -t 'geekhouse/#' -v

# Publish test message
mosquitto_pub -t 'geekhouse/test/sensors/1/value' -m '{"value":23.2}'
```

## User experience examples

### Example 1: Simple temperature logging

```
User: "Start collecting temperature from sensor 3 every second and save to temp.csv"

Claude: I'll start collecting temperature data from sensor 3.
        [calls start_data_collection(sensor_id="3", interval_seconds=1, output_file="temp.csv")]

MCP Server: Collection started (ID: col_abc123)

[... time passes ...]

User: "Stop the collection and tell me what you collected"

Claude: Stopping data collection...
        [calls stop_data_collection(collection_id="col_abc123")]

        Collection complete:
        - Collected 3,600 readings over 1 hour
        - Temperature range: 22.3°C to 24.1°C
        - Mean: 23.2°C, Standard deviation: 0.4°C
        - Data saved to temp.csv (145 KB)
```

### Example 2: Multi-sensor experiment

```
User: "I want to run an experiment. Collect data from all light sensors every 5 seconds
       for 30 minutes. Save each sensor to a separate file."

Claude: I'll set up data collection from both light sensors.
        [calls start_data_collection for sensor 2]
        [calls start_data_collection for sensor 3]

        Started collections:
        - Sensor 2 (roof light) → light_roof.csv
        - Sensor 3 (garden light) → light_garden.csv
        Duration: 30 minutes

        I'll notify you when complete.

[... 30 minutes later ...]

Claude: Data collection complete:

        Roof light sensor:
        - 360 readings collected
        - Range: 523-892 lux
        - Mean: 729 lux

        Garden light sensor:
        - 360 readings collected
        - Range: 512-876 lux
        - Mean: 726 lux

        Files ready for analysis.
```

### Example 3: Continuous monitoring with MQTT

```
User: "Monitor temperature sensor 3 continuously and save to a file.
       I'll tell you when to stop."

Claude: Starting continuous temperature monitoring...
        [calls start_data_collection(sensor_id="3", interval_seconds=1,
                                      duration_seconds=0, output_file="temp_continuous.csv")]

        Collection running. Data is being saved to temp_continuous.csv in real-time.

[... hours/days later ...]

User: "Stop monitoring"

Claude: Stopping temperature monitoring...
        [calls stop_data_collection(...)]

        Monitoring stopped:
        - Collected 86,400 readings over 24 hours
        - Data saved to temp_continuous.csv (3.2 MB)
```

## Summary and recommendation

**Phase 5A (immediate implementation):**
- REST API polling with direct file writing
- Tools: start_data_collection, stop_data_collection, list_active_collections
- Background goroutines handle collection loop
- CSV/JSON/JSONL output formats
- No LLM involvement in data loop
- Works with existing firmware

**Phase 5B (upgrade path):**
- Add MQTT pub/sub architecture
- Lower latency, multiple consumers
- Minimal firmware changes (add MQTT publishing)
- Same tool interface (transparent to users)
- Better for research scenarios

**Decision:** Start with Phase 5A, design with Phase 5B in mind for easy upgrade.

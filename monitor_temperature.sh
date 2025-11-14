#!/bin/bash

# Monitor temperature sensor for 10 seconds
# Saves readings to timestamped file

# Generate timestamped filename
TIMESTAMP=$(date +"%Y%m%d_%H%M%S")
OUTPUT_FILE="temperature_log_${TIMESTAMP}.json"

echo "Starting temperature monitoring..."
echo "Saving to: $OUTPUT_FILE"
echo ""

# Create JSON array structure
echo "[" > "$OUTPUT_FILE"

# Read sensor 10 times at 1-second intervals
for i in {1..10}; do
    READING_TIME=$(date -u +"%Y-%m-%dT%H:%M:%S.%3NZ")

    # Fetch sensor data from IoT device
    SENSOR_DATA=$(curl -s http://192.168.1.130/sensors/4/value)

    # Create reading entry with timestamp
    READING=$(jq -n \
        --arg timestamp "$READING_TIME" \
        --argjson data "$SENSOR_DATA" \
        '{
            timestamp: $timestamp,
            reading_number: '"$i"',
            data: $data
        }')

    # Add comma separator except for last entry
    if [ $i -lt 10 ]; then
        echo "  $READING," >> "$OUTPUT_FILE"
    else
        echo "  $READING" >> "$OUTPUT_FILE"
    fi

    # Display to console
    echo "[$i/10] $READING_TIME - $(echo "$SENSOR_DATA" | jq -r '.data.calibrated_value')°C"

    # Wait 1 second before next reading (except on last iteration)
    if [ $i -lt 10 ]; then
        sleep 1
    fi
done

# Close JSON array
echo "]" >> "$OUTPUT_FILE"

echo ""
echo "Monitoring complete. Data saved to: $OUTPUT_FILE"

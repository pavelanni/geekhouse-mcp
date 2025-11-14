package models

// Device represents a generic IoT device
type Device struct {
	ID       string            `json:"id"`
	Type     string            `json:"type"`
	Name     string            `json:"name"`
	Location string            `json:"location"`
	Links    map[string]Link   `json:"_links,omitempty"`
	Metadata map[string]string `json:"metadata,omitempty"`
}

// Link represents a HATEOAS link
type Link struct {
	Href      string `json:"href"`
	Method    string `json:"method,omitempty"`
	Templated bool   `json:"templated,omitempty"`
}

// LED represents an LED device
type LED struct {
	ID       string          `json:"id"`
	Color    string          `json:"color"`
	Location string          `json:"location"`
	State    bool            `json:"state"`
	Links    map[string]Link `json:"_links,omitempty"`
}

// Sensor represents a sensor device
type Sensor struct {
	ID              string          `json:"id"`
	Type            string          `json:"type"`
	Location        string          `json:"location"`
	Unit            string          `json:"unit"`
	RawValue        int             `json:"raw_value,omitempty"`
	CalibratedValue float64         `json:"calibrated_value,omitempty"`
	Config          CalibrationInfo `json:"config,omitempty"`
	Links           map[string]Link `json:"_links,omitempty"`
}

// CalibrationInfo represents sensor calibration configuration
type CalibrationInfo struct {
	Type   string         `json:"type"`   // "linear" or "polynomial"
	Params map[string]any `json:"params"` // m, b for linear; coefficients for polynomial
}

// Motor represents a motor device
type Motor struct {
	ID       string          `json:"id"`
	Type     string          `json:"type"`
	Location string          `json:"location"`
	State    bool            `json:"state"`
	Links    map[string]Link `json:"_links,omitempty"`
}

// LCD represents an LCD display
type LCD struct {
	Type          string          `json:"type"`
	MaxChars      int             `json:"max_chars"`
	MaxLines      int             `json:"max_lines"`
	CharsPerLine  int             `json:"chars_per_line"`
	CurrentText   string          `json:"current_text,omitempty"`
	Links         map[string]Link `json:"_links,omitempty"`
}

// APIResponse represents a generic API response with HATEOAS links
type APIResponse struct {
	Data  any             `json:"data"`
	Links map[string]Link `json:"_links,omitempty"`
}

// ErrorResponse represents an error from the API
type ErrorResponse struct {
	Error string          `json:"error"`
	Links map[string]Link `json:"_links,omitempty"`
}

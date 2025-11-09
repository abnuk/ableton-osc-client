package state

// Device represents an Ableton Live device (instrument or effect)
type Device struct {
	TrackID     int `json:"trackId"`
	DeviceID    int `json:"deviceId"`
	
	// Basic properties
	Name      string `json:"name"`
	ClassName string `json:"className"`
	Type      int    `json:"type"` // 1=audio_effect, 2=instrument, 4=midi_effect
	
	// Parameters
	Parameters []*DeviceParameter `json:"parameters"`
}

// DeviceParameter represents a device parameter
type DeviceParameter struct {
	Index        int     `json:"index"`
	Name         string  `json:"name"`
	Value        float64 `json:"value"`
	Min          float64 `json:"min"`
	Max          float64 `json:"max"`
	IsQuantized  bool    `json:"isQuantized"`
	ValueString  string  `json:"valueString,omitempty"`
}

// NewDevice creates a new Device
func NewDevice(trackID, deviceID int) *Device {
	return &Device{
		TrackID:    trackID,
		DeviceID:   deviceID,
		Parameters: make([]*DeviceParameter, 0),
	}
}

// GetParameter returns a parameter by index
func (d *Device) GetParameter(index int) *DeviceParameter {
	if index >= 0 && index < len(d.Parameters) {
		return d.Parameters[index]
	}
	return nil
}

// SetParameters replaces all parameters
func (d *Device) SetParameters(params []*DeviceParameter) {
	d.Parameters = params
}

// GetDeviceTypeName returns a human-readable type name
func (d *Device) GetDeviceTypeName() string {
	switch d.Type {
	case 1:
		return "audio_effect"
	case 2:
		return "instrument"
	case 4:
		return "midi_effect"
	default:
		return "unknown"
	}
}


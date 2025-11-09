package state

// Track represents an Ableton Live track
type Track struct {
	ID int `json:"id"`
	
	// Basic properties
	Name       string `json:"name"`
	Color      int    `json:"color"`
	ColorIndex int    `json:"colorIndex"`
	
	// Mixer
	Volume  float64 `json:"volume"`
	Panning float64 `json:"panning"`
	Sends   []float64 `json:"sends,omitempty"`
	
	// State
	Mute bool `json:"mute"`
	Solo bool `json:"solo"`
	Arm  bool `json:"arm"`
	
	// Capabilities
	CanBeArmed     bool `json:"canBeArmed"`
	HasAudioInput  bool `json:"hasAudioInput"`
	HasAudioOutput bool `json:"hasAudioOutput"`
	HasMIDIInput   bool `json:"hasMidiInput"`
	HasMIDIOutput  bool `json:"hasMidiOutput"`
	
	// Routing
	InputRoutingType     string `json:"inputRoutingType,omitempty"`
	InputRoutingChannel  string `json:"inputRoutingChannel,omitempty"`
	OutputRoutingType    string `json:"outputRoutingType,omitempty"`
	OutputRoutingChannel string `json:"outputRoutingChannel,omitempty"`
	
	// Monitoring
	CurrentMonitoringState int `json:"currentMonitoringState"`
	
	// Grouping
	IsFoldable bool `json:"isFoldable"`
	IsGrouped  bool `json:"isGrouped"`
	IsVisible  bool `json:"isVisible"`
	FoldState  bool `json:"foldState"`
	
	// Playing state
	FiredSlotIndex   int `json:"firedSlotIndex"`
	PlayingSlotIndex int `json:"playingSlotIndex"`
	
	// Meters
	OutputMeterLeft  float64 `json:"outputMeterLeft"`
	OutputMeterRight float64 `json:"outputMeterRight"`
	OutputMeterLevel float64 `json:"outputMeterLevel"`
	
	// Children
	Clips   map[int]*Clip   `json:"clips"`   // clipIndex -> Clip
	Devices []*Device       `json:"devices"` // ordered list
}

// NewTrack creates a new Track with the given ID
func NewTrack(id int) *Track {
	return &Track{
		ID:      id,
		Clips:   make(map[int]*Clip),
		Devices: make([]*Device, 0),
		Sends:   make([]float64, 0),
		Volume:  0.85,
		Panning: 0.0,
		FiredSlotIndex:   -1,
		PlayingSlotIndex: -1,
	}
}

// GetClip returns a clip by index
func (t *Track) GetClip(clipIndex int) *Clip {
	return t.Clips[clipIndex]
}

// AddClip adds or updates a clip
func (t *Track) AddClip(clipIndex int, clip *Clip) {
	t.Clips[clipIndex] = clip
}

// RemoveClip removes a clip by index
func (t *Track) RemoveClip(clipIndex int) {
	delete(t.Clips, clipIndex)
}

// GetDevice returns a device by index
func (t *Track) GetDevice(deviceIndex int) *Device {
	if deviceIndex >= 0 && deviceIndex < len(t.Devices) {
		return t.Devices[deviceIndex]
	}
	return nil
}

// AddDevice adds a device at the specified index
func (t *Track) AddDevice(device *Device) {
	t.Devices = append(t.Devices, device)
}

// SetDevices replaces all devices
func (t *Track) SetDevices(devices []*Device) {
	t.Devices = devices
}


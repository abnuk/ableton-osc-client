package state

// Clip represents an Ableton Live clip
type Clip struct {
	TrackID int `json:"trackId"`
	ClipID  int `json:"clipId"`
	
	// Basic properties
	Name  string `json:"name"`
	Color int    `json:"color"`
	
	// Type
	IsAudioClip bool `json:"isAudioClip"`
	IsMIDIClip  bool `json:"isMidiClip"`
	
	// Playback
	IsPlaying      bool    `json:"isPlaying"`
	IsRecording    bool    `json:"isRecording"`
	PlayingPosition float64 `json:"playingPosition"`
	
	// Length & Loop
	Length    float64 `json:"length"`
	LoopStart float64 `json:"loopStart"`
	LoopEnd   float64 `json:"loopEnd"`
	
	// Markers
	StartMarker float64 `json:"startMarker"`
	EndMarker   float64 `json:"endMarker"`
	
	// Audio properties
	Gain        float64 `json:"gain"`
	PitchCoarse int     `json:"pitchCoarse"`
	PitchFine   int     `json:"pitchFine"`
	Warping     bool    `json:"warping"`
	
	// File
	FilePath string `json:"filePath,omitempty"`
}

// NewClip creates a new Clip
func NewClip(trackID, clipID int) *Clip {
	return &Clip{
		TrackID: trackID,
		ClipID:  clipID,
		Gain:    1.0,
	}
}


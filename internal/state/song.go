package state

// Song represents the Ableton Live song state
type Song struct {
	// Playback
	IsPlaying       bool    `json:"isPlaying"`
	CurrentSongTime float64 `json:"currentSongTime"`
	
	// Tempo & Time Signature
	Tempo                  float64 `json:"tempo"`
	SignatureNumerator     int     `json:"signatureNumerator"`
	SignatureDenominator   int     `json:"signatureDenominator"`
	
	// Recording
	SessionRecord      bool `json:"sessionRecord"`
	SessionRecordStatus int  `json:"sessionRecordStatus"`
	ArrangementOverdub bool `json:"arrangementOverdub"`
	RecordMode         int  `json:"recordMode"`
	
	// Loop
	Loop       bool    `json:"loop"`
	LoopStart  float64 `json:"loopStart"`
	LoopLength float64 `json:"loopLength"`
	
	// Metronome
	Metronome bool `json:"metronome"`
	
	// Quantization
	ClipTriggerQuantization   int `json:"clipTriggerQuantization"`
	MIDIRecordingQuantization int `json:"midiRecordingQuantization"`
	
	// Structure
	NumTracks  int `json:"numTracks"`
	NumScenes  int `json:"numScenes"`
	SongLength float64 `json:"songLength"`
	
	// Undo/Redo
	CanUndo bool `json:"canUndo"`
	CanRedo bool `json:"canRedo"`
	
	// Groove
	GrooveAmount float64 `json:"grooveAmount"`
	
	// Misc
	BackToArranger bool `json:"backToArranger"`
	PunchIn        bool `json:"punchIn"`
	PunchOut       bool `json:"punchOut"`
	NudgeUp        bool `json:"nudgeUp"`
	NudgeDown      bool `json:"nudgeDown"`
}

// NewSong creates a new Song with default values
func NewSong() *Song {
	return &Song{
		Tempo:                  120.0,
		SignatureNumerator:     4,
		SignatureDenominator:   4,
	}
}


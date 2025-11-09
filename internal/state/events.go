package state

import (
	"time"
)

// Event represents a state change event
type Event struct {
	Type      EventType   `json:"type"`
	Timestamp time.Time   `json:"timestamp"`
	Data      interface{} `json:"data"`
}

// EventType represents the type of state change
type EventType string

// Event types
const (
	// Song events
	EventSongTempoChanged       EventType = "song.tempo.changed"
	EventSongIsPlayingChanged   EventType = "song.is_playing.changed"
	EventSongCurrentTimeChanged EventType = "song.current_song_time.changed"
	EventSongSessionRecordChanged EventType = "song.session_record.changed"
	EventSongMetronomeChanged   EventType = "song.metronome.changed"
	EventSongLoopChanged        EventType = "song.loop.changed"
	
	// Track events
	EventTrackAdded         EventType = "track.added"
	EventTrackDeleted       EventType = "track.deleted"
	EventTrackNameChanged   EventType = "track.name.changed"
	EventTrackVolumeChanged EventType = "track.volume.changed"
	EventTrackPanningChanged EventType = "track.panning.changed"
	EventTrackMuteChanged   EventType = "track.mute.changed"
	EventTrackSoloChanged   EventType = "track.solo.changed"
	EventTrackArmChanged    EventType = "track.arm.changed"
	EventTrackColorChanged  EventType = "track.color.changed"
	
	// Clip events
	EventClipAdded                 EventType = "clip.added"
	EventClipDeleted               EventType = "clip.deleted"
	EventClipNameChanged           EventType = "clip.name.changed"
	EventClipIsPlayingChanged      EventType = "clip.is_playing.changed"
	EventClipPlayingPositionChanged EventType = "clip.playing_position.changed"
	EventClipLengthChanged         EventType = "clip.length.changed"
	EventClipColorChanged          EventType = "clip.color.changed"
	
	// Device events
	EventDeviceAdded           EventType = "device.added"
	EventDeviceDeleted         EventType = "device.deleted"
	EventDeviceParameterChanged EventType = "device.parameter.changed"
)

// SongEventData contains data for song events
type SongEventData struct {
	Value interface{} `json:"value"`
}

// TrackEventData contains data for track events
type TrackEventData struct {
	TrackID int         `json:"trackId"`
	Track   *Track      `json:"track,omitempty"`
}

// TrackPropertyEventData contains data for track property change events
type TrackPropertyEventData struct {
	TrackID int         `json:"trackId"`
	Value   interface{} `json:"value"`
}

// ClipEventData contains data for clip events
type ClipEventData struct {
	TrackID int    `json:"trackId"`
	ClipID  int    `json:"clipId"`
	Clip    *Clip  `json:"clip,omitempty"`
}

// ClipPropertyEventData contains data for clip property change events
type ClipPropertyEventData struct {
	TrackID int         `json:"trackId"`
	ClipID  int         `json:"clipId"`
	Value   interface{} `json:"value"`
}

// DeviceEventData contains data for device events
type DeviceEventData struct {
	TrackID  int     `json:"trackId"`
	DeviceID int     `json:"deviceId"`
	Device   *Device `json:"device,omitempty"`
}

// DeviceParameterEventData contains data for device parameter change events
type DeviceParameterEventData struct {
	TrackID     int     `json:"trackId"`
	DeviceID    int     `json:"deviceId"`
	ParameterID int     `json:"parameterId"`
	Value       float64 `json:"value"`
}

// NewSongEvent creates a new song event
func NewSongEvent(eventType EventType, value interface{}) Event {
	return Event{
		Type:      eventType,
		Timestamp: time.Now(),
		Data: SongEventData{
			Value: value,
		},
	}
}

// NewTrackEvent creates a new track event
func NewTrackEvent(eventType EventType, trackID int, track *Track) Event {
	return Event{
		Type:      eventType,
		Timestamp: time.Now(),
		Data: TrackEventData{
			TrackID: trackID,
			Track:   track,
		},
	}
}

// NewTrackPropertyEvent creates a new track property change event
func NewTrackPropertyEvent(eventType EventType, trackID int, value interface{}) Event {
	return Event{
		Type:      eventType,
		Timestamp: time.Now(),
		Data: TrackPropertyEventData{
			TrackID: trackID,
			Value:   value,
		},
	}
}

// NewClipEvent creates a new clip event
func NewClipEvent(eventType EventType, trackID, clipID int, clip *Clip) Event {
	return Event{
		Type:      eventType,
		Timestamp: time.Now(),
		Data: ClipEventData{
			TrackID: trackID,
			ClipID:  clipID,
			Clip:    clip,
		},
	}
}

// NewClipPropertyEvent creates a new clip property change event
func NewClipPropertyEvent(eventType EventType, trackID, clipID int, value interface{}) Event {
	return Event{
		Type:      eventType,
		Timestamp: time.Now(),
		Data: ClipPropertyEventData{
			TrackID: trackID,
			ClipID:  clipID,
			Value:   value,
		},
	}
}

// NewDeviceEvent creates a new device event
func NewDeviceEvent(eventType EventType, trackID, deviceID int, device *Device) Event {
	return Event{
		Type:      eventType,
		Timestamp: time.Now(),
		Data: DeviceEventData{
			TrackID:  trackID,
			DeviceID: deviceID,
			Device:   device,
		},
	}
}

// NewDeviceParameterEvent creates a new device parameter change event
func NewDeviceParameterEvent(trackID, deviceID, paramID int, value float64) Event {
	return Event{
		Type:      EventDeviceParameterChanged,
		Timestamp: time.Now(),
		Data: DeviceParameterEventData{
			TrackID:     trackID,
			DeviceID:    deviceID,
			ParameterID: paramID,
			Value:       value,
		},
	}
}


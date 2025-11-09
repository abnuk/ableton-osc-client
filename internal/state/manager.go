package state

import (
	"sync"
)

// Manager manages the complete Ableton Live state in memory
type Manager struct {
	song   *Song
	tracks map[int]*Track
	
	mu sync.RWMutex
	
	eventListeners []EventListener
	eventMu        sync.RWMutex
}

// EventListener is a function that receives state change events
type EventListener func(event Event)

// NewManager creates a new state manager
func NewManager() *Manager {
	return &Manager{
		song:           NewSong(),
		tracks:         make(map[int]*Track),
		eventListeners: make([]EventListener, 0),
	}
}

// === Song Methods ===

// GetSong returns the current song state (read-only copy)
func (m *Manager) GetSong() Song {
	m.mu.RLock()
	defer m.mu.RUnlock()
	return *m.song
}

// UpdateSong updates song properties
func (m *Manager) UpdateSong(fn func(*Song)) {
	m.mu.Lock()
	fn(m.song)
	m.mu.Unlock()
}

// SetSongTempo sets the song tempo
func (m *Manager) SetSongTempo(tempo float64) {
	m.mu.Lock()
	m.song.Tempo = tempo
	m.mu.Unlock()
	m.emitEvent(NewSongEvent(EventSongTempoChanged, tempo))
}

// SetSongIsPlaying sets the song playing state
func (m *Manager) SetSongIsPlaying(isPlaying bool) {
	m.mu.Lock()
	m.song.IsPlaying = isPlaying
	m.mu.Unlock()
	m.emitEvent(NewSongEvent(EventSongIsPlayingChanged, isPlaying))
}

// SetSongCurrentTime sets the current song time
func (m *Manager) SetSongCurrentTime(time float64) {
	m.mu.Lock()
	m.song.CurrentSongTime = time
	m.mu.Unlock()
	m.emitEvent(NewSongEvent(EventSongCurrentTimeChanged, time))
}

// === Track Methods ===

// GetTracks returns all tracks (read-only copies)
func (m *Manager) GetTracks() []*Track {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	tracks := make([]*Track, 0, len(m.tracks))
	for _, track := range m.tracks {
		trackCopy := *track
		tracks = append(tracks, &trackCopy)
	}
	return tracks
}

// GetTrack returns a track by ID
func (m *Manager) GetTrack(trackID int) *Track {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	if track, exists := m.tracks[trackID]; exists {
		trackCopy := *track
		return &trackCopy
	}
	return nil
}

// AddTrack adds a new track
func (m *Manager) AddTrack(track *Track) {
	m.mu.Lock()
	m.tracks[track.ID] = track
	m.song.NumTracks = len(m.tracks)
	m.mu.Unlock()
	m.emitEvent(NewTrackEvent(EventTrackAdded, track.ID, track))
}

// RemoveTrack removes a track
func (m *Manager) RemoveTrack(trackID int) {
	m.mu.Lock()
	delete(m.tracks, trackID)
	m.song.NumTracks = len(m.tracks)
	m.mu.Unlock()
	m.emitEvent(NewTrackEvent(EventTrackDeleted, trackID, nil))
}

// UpdateTrack updates a track
func (m *Manager) UpdateTrack(trackID int, fn func(*Track)) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		fn(track)
	}
	m.mu.Unlock()
}

// SetTrackName sets a track's name
func (m *Manager) SetTrackName(trackID int, name string) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		track.Name = name
	}
	m.mu.Unlock()
	m.emitEvent(NewTrackPropertyEvent(EventTrackNameChanged, trackID, name))
}

// SetTrackVolume sets a track's volume
func (m *Manager) SetTrackVolume(trackID int, volume float64) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		track.Volume = volume
	}
	m.mu.Unlock()
	m.emitEvent(NewTrackPropertyEvent(EventTrackVolumeChanged, trackID, volume))
}

// SetTrackMute sets a track's mute state
func (m *Manager) SetTrackMute(trackID int, mute bool) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		track.Mute = mute
	}
	m.mu.Unlock()
	m.emitEvent(NewTrackPropertyEvent(EventTrackMuteChanged, trackID, mute))
}

// SetTrackSolo sets a track's solo state
func (m *Manager) SetTrackSolo(trackID int, solo bool) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		track.Solo = solo
	}
	m.mu.Unlock()
	m.emitEvent(NewTrackPropertyEvent(EventTrackSoloChanged, trackID, solo))
}

// SetTrackArm sets a track's arm state
func (m *Manager) SetTrackArm(trackID int, arm bool) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		track.Arm = arm
	}
	m.mu.Unlock()
	m.emitEvent(NewTrackPropertyEvent(EventTrackArmChanged, trackID, arm))
}

// === Clip Methods ===

// AddClip adds a clip to a track
func (m *Manager) AddClip(trackID, clipID int, clip *Clip) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		track.AddClip(clipID, clip)
	}
	m.mu.Unlock()
	m.emitEvent(NewClipEvent(EventClipAdded, trackID, clipID, clip))
}

// RemoveClip removes a clip from a track
func (m *Manager) RemoveClip(trackID, clipID int) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		track.RemoveClip(clipID)
	}
	m.mu.Unlock()
	m.emitEvent(NewClipEvent(EventClipDeleted, trackID, clipID, nil))
}

// UpdateClip updates a clip
func (m *Manager) UpdateClip(trackID, clipID int, fn func(*Clip)) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		if clip := track.GetClip(clipID); clip != nil {
			fn(clip)
		}
	}
	m.mu.Unlock()
}

// SetClipName sets a clip's name
func (m *Manager) SetClipName(trackID, clipID int, name string) {
	m.UpdateClip(trackID, clipID, func(c *Clip) {
		c.Name = name
	})
	m.emitEvent(NewClipPropertyEvent(EventClipNameChanged, trackID, clipID, name))
}

// SetClipIsPlaying sets a clip's playing state
func (m *Manager) SetClipIsPlaying(trackID, clipID int, isPlaying bool) {
	m.UpdateClip(trackID, clipID, func(c *Clip) {
		c.IsPlaying = isPlaying
	})
	m.emitEvent(NewClipPropertyEvent(EventClipIsPlayingChanged, trackID, clipID, isPlaying))
}

// SetClipPlayingPosition sets a clip's playing position
func (m *Manager) SetClipPlayingPosition(trackID, clipID int, position float64) {
	m.UpdateClip(trackID, clipID, func(c *Clip) {
		c.PlayingPosition = position
	})
	m.emitEvent(NewClipPropertyEvent(EventClipPlayingPositionChanged, trackID, clipID, position))
}

// === Device Methods ===

// AddDevice adds a device to a track
func (m *Manager) AddDevice(trackID int, device *Device) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		track.AddDevice(device)
	}
	m.mu.Unlock()
	m.emitEvent(NewDeviceEvent(EventDeviceAdded, trackID, device.DeviceID, device))
}

// UpdateDevice updates a device
func (m *Manager) UpdateDevice(trackID, deviceID int, fn func(*Device)) {
	m.mu.Lock()
	if track, exists := m.tracks[trackID]; exists {
		if device := track.GetDevice(deviceID); device != nil {
			fn(device)
		}
	}
	m.mu.Unlock()
}

// SetDeviceParameterValue sets a device parameter value
func (m *Manager) SetDeviceParameterValue(trackID, deviceID, paramID int, value float64) {
	m.UpdateDevice(trackID, deviceID, func(d *Device) {
		if param := d.GetParameter(paramID); param != nil {
			param.Value = value
		}
	})
	m.emitEvent(NewDeviceParameterEvent(trackID, deviceID, paramID, value))
}

// === Event System ===

// AddEventListener registers an event listener
func (m *Manager) AddEventListener(listener EventListener) {
	m.eventMu.Lock()
	defer m.eventMu.Unlock()
	m.eventListeners = append(m.eventListeners, listener)
}

// emitEvent sends an event to all listeners
func (m *Manager) emitEvent(event Event) {
	m.eventMu.RLock()
	listeners := make([]EventListener, len(m.eventListeners))
	copy(listeners, m.eventListeners)
	m.eventMu.RUnlock()
	
	for _, listener := range listeners {
		go listener(event)
	}
}

// GetFullState returns the complete state
func (m *Manager) GetFullState() FullState {
	m.mu.RLock()
	defer m.mu.RUnlock()
	
	tracks := make([]*Track, 0, len(m.tracks))
	for _, track := range m.tracks {
		trackCopy := *track
		tracks = append(tracks, &trackCopy)
	}
	
	return FullState{
		Song:   *m.song,
		Tracks: tracks,
	}
}

// FullState represents the complete Ableton Live state
type FullState struct {
	Song   Song     `json:"song"`
	Tracks []*Track `json:"tracks"`
}


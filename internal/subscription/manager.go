package subscription

import (
	"log/slog"
	"sync"

	"github.com/abnuk/ableton-osc-client/internal/osc"
	"github.com/abnuk/ableton-osc-client/internal/state"
	gosc "github.com/hypebeast/go-osc/osc"
)

// Manager manages OSC subscriptions and handles incoming subscription callbacks
type Manager struct {
	oscClient    *osc.Client
	stateManager *state.Manager
	logger       *slog.Logger
	
	subscriptions map[string]bool
	mu            sync.RWMutex
}

// NewManager creates a new subscription manager
func NewManager(oscClient *osc.Client, stateManager *state.Manager, logger *slog.Logger) *Manager {
	return &Manager{
		oscClient:     oscClient,
		stateManager:  stateManager,
		logger:        logger,
		subscriptions: make(map[string]bool),
	}
}

// Start begins handling OSC subscription callbacks
func (m *Manager) Start() {
	m.logger.Info("Starting subscription manager")
	
	// Register handlers for song property changes
	m.oscClient.AddHandler(osc.AddrSongGetTempo, m.handleSongTempo)
	m.oscClient.AddHandler(osc.AddrSongGetIsPlaying, m.handleSongIsPlaying)
	m.oscClient.AddHandler(osc.AddrSongGetCurrentSongTime, m.handleSongCurrentTime)
	m.oscClient.AddHandler(osc.AddrSongGetSessionRecord, m.handleSongSessionRecord)
	m.oscClient.AddHandler(osc.AddrSongGetMetronome, m.handleSongMetronome)
	
	// Register handlers for track property changes
	m.oscClient.AddHandler(osc.AddrTrackGetName, m.handleTrackName)
	m.oscClient.AddHandler(osc.AddrTrackGetVolume, m.handleTrackVolume)
	m.oscClient.AddHandler(osc.AddrTrackGetPanning, m.handleTrackPanning)
	m.oscClient.AddHandler(osc.AddrTrackGetMute, m.handleTrackMute)
	m.oscClient.AddHandler(osc.AddrTrackGetSolo, m.handleTrackSolo)
	m.oscClient.AddHandler(osc.AddrTrackGetArm, m.handleTrackArm)
	m.oscClient.AddHandler(osc.AddrTrackGetColor, m.handleTrackColor)
	
	// Register handlers for clip property changes
	m.oscClient.AddHandler(osc.AddrClipGetName, m.handleClipName)
	m.oscClient.AddHandler(osc.AddrClipGetIsPlaying, m.handleClipIsPlaying)
	m.oscClient.AddHandler(osc.AddrClipGetPlayingPosition, m.handleClipPlayingPosition)
	m.oscClient.AddHandler(osc.AddrClipGetLength, m.handleClipLength)
	m.oscClient.AddHandler(osc.AddrClipGetColor, m.handleClipColor)
	
	// Register handlers for device parameter changes
	m.oscClient.AddHandler(osc.AddrDeviceGetParameterValue, m.handleDeviceParameterValue)
}

// === Song Handlers ===

func (m *Manager) handleSongTempo(msg *gosc.Message) {
	if len(msg.Arguments) > 0 {
		if tempo, err := osc.ParseFloat(msg.Arguments[0]); err == nil {
			m.stateManager.SetSongTempo(tempo)
		}
	}
}

func (m *Manager) handleSongIsPlaying(msg *gosc.Message) {
	if len(msg.Arguments) > 0 {
		if isPlaying, err := osc.ParseBool(msg.Arguments[0]); err == nil {
			m.stateManager.SetSongIsPlaying(isPlaying)
		}
	}
}

func (m *Manager) handleSongCurrentTime(msg *gosc.Message) {
	if len(msg.Arguments) > 0 {
		if time, err := osc.ParseFloat(msg.Arguments[0]); err == nil {
			m.stateManager.SetSongCurrentTime(time)
		}
	}
}

func (m *Manager) handleSongSessionRecord(msg *gosc.Message) {
	if len(msg.Arguments) > 0 {
		if sessionRecord, err := osc.ParseBool(msg.Arguments[0]); err == nil {
			m.stateManager.UpdateSong(func(s *state.Song) {
				s.SessionRecord = sessionRecord
			})
			m.stateManager.AddEventListener(func(e state.Event) {})
		}
	}
}

func (m *Manager) handleSongMetronome(msg *gosc.Message) {
	if len(msg.Arguments) > 0 {
		if metronome, err := osc.ParseBool(msg.Arguments[0]); err == nil {
			m.stateManager.UpdateSong(func(s *state.Song) {
				s.Metronome = metronome
			})
		}
	}
}

// === Track Handlers ===

func (m *Manager) handleTrackName(msg *gosc.Message) {
	if len(msg.Arguments) >= 2 {
		trackID, err := osc.ParseInt32(msg.Arguments[0])
		if err != nil {
			return
		}
		name, err := osc.ParseString(msg.Arguments[1])
		if err != nil {
			return
		}
		m.stateManager.SetTrackName(trackID, name)
	}
}

func (m *Manager) handleTrackVolume(msg *gosc.Message) {
	if len(msg.Arguments) >= 2 {
		trackID, err := osc.ParseInt32(msg.Arguments[0])
		if err != nil {
			return
		}
		volume, err := osc.ParseFloat(msg.Arguments[1])
		if err != nil {
			return
		}
		m.stateManager.SetTrackVolume(trackID, volume)
	}
}

func (m *Manager) handleTrackPanning(msg *gosc.Message) {
	if len(msg.Arguments) >= 2 {
		trackID, err := osc.ParseInt32(msg.Arguments[0])
		if err != nil {
			return
		}
		panning, err := osc.ParseFloat(msg.Arguments[1])
		if err != nil {
			return
		}
		m.stateManager.UpdateTrack(trackID, func(t *state.Track) {
			t.Panning = panning
		})
	}
}

func (m *Manager) handleTrackMute(msg *gosc.Message) {
	if len(msg.Arguments) >= 2 {
		trackID, err := osc.ParseInt32(msg.Arguments[0])
		if err != nil {
			return
		}
		mute, err := osc.ParseBool(msg.Arguments[1])
		if err != nil {
			return
		}
		m.stateManager.SetTrackMute(trackID, mute)
	}
}

func (m *Manager) handleTrackSolo(msg *gosc.Message) {
	if len(msg.Arguments) >= 2 {
		trackID, err := osc.ParseInt32(msg.Arguments[0])
		if err != nil {
			return
		}
		solo, err := osc.ParseBool(msg.Arguments[1])
		if err != nil {
			return
		}
		m.stateManager.SetTrackSolo(trackID, solo)
	}
}

func (m *Manager) handleTrackArm(msg *gosc.Message) {
	if len(msg.Arguments) >= 2 {
		trackID, err := osc.ParseInt32(msg.Arguments[0])
		if err != nil {
			return
		}
		arm, err := osc.ParseBool(msg.Arguments[1])
		if err != nil {
			return
		}
		m.stateManager.SetTrackArm(trackID, arm)
	}
}

func (m *Manager) handleTrackColor(msg *gosc.Message) {
	if len(msg.Arguments) >= 2 {
		trackID, err := osc.ParseInt32(msg.Arguments[0])
		if err != nil {
			return
		}
		color, err := osc.ParseInt32(msg.Arguments[1])
		if err != nil {
			return
		}
		m.stateManager.UpdateTrack(trackID, func(t *state.Track) {
			t.Color = color
		})
	}
}

// === Clip Handlers ===

func (m *Manager) handleClipName(msg *gosc.Message) {
	if len(msg.Arguments) >= 3 {
		trackID, _ := osc.ParseInt32(msg.Arguments[0])
		clipID, _ := osc.ParseInt32(msg.Arguments[1])
		name, err := osc.ParseString(msg.Arguments[2])
		if err != nil {
			return
		}
		m.stateManager.SetClipName(trackID, clipID, name)
	}
}

func (m *Manager) handleClipIsPlaying(msg *gosc.Message) {
	if len(msg.Arguments) >= 3 {
		trackID, _ := osc.ParseInt32(msg.Arguments[0])
		clipID, _ := osc.ParseInt32(msg.Arguments[1])
		isPlaying, err := osc.ParseBool(msg.Arguments[2])
		if err != nil {
			return
		}
		m.stateManager.SetClipIsPlaying(trackID, clipID, isPlaying)
	}
}

func (m *Manager) handleClipPlayingPosition(msg *gosc.Message) {
	if len(msg.Arguments) >= 3 {
		trackID, _ := osc.ParseInt32(msg.Arguments[0])
		clipID, _ := osc.ParseInt32(msg.Arguments[1])
		position, err := osc.ParseFloat(msg.Arguments[2])
		if err != nil {
			return
		}
		m.stateManager.SetClipPlayingPosition(trackID, clipID, position)
	}
}

func (m *Manager) handleClipLength(msg *gosc.Message) {
	if len(msg.Arguments) >= 3 {
		trackID, _ := osc.ParseInt32(msg.Arguments[0])
		clipID, _ := osc.ParseInt32(msg.Arguments[1])
		length, err := osc.ParseFloat(msg.Arguments[2])
		if err != nil {
			return
		}
		m.stateManager.UpdateClip(trackID, clipID, func(c *state.Clip) {
			c.Length = length
		})
	}
}

func (m *Manager) handleClipColor(msg *gosc.Message) {
	if len(msg.Arguments) >= 3 {
		trackID, _ := osc.ParseInt32(msg.Arguments[0])
		clipID, _ := osc.ParseInt32(msg.Arguments[1])
		color, err := osc.ParseInt32(msg.Arguments[2])
		if err != nil {
			return
		}
		m.stateManager.UpdateClip(trackID, clipID, func(c *state.Clip) {
			c.Color = color
		})
	}
}

// === Device Handlers ===

func (m *Manager) handleDeviceParameterValue(msg *gosc.Message) {
	if len(msg.Arguments) >= 4 {
		trackID, _ := osc.ParseInt32(msg.Arguments[0])
		deviceID, _ := osc.ParseInt32(msg.Arguments[1])
		paramID, _ := osc.ParseInt32(msg.Arguments[2])
		value, err := osc.ParseFloat(msg.Arguments[3])
		if err != nil {
			return
		}
		m.stateManager.SetDeviceParameterValue(trackID, deviceID, paramID, value)
	}
}

// SubscribeToTrack subscribes to all properties of a track
func (m *Manager) SubscribeToTrack(trackID int) error {
	m.logger.Debug("Subscribing to track", "trackId", trackID)
	
	addresses := []string{
		osc.AddrTrackStartListenName,
		osc.AddrTrackStartListenVolume,
		osc.AddrTrackStartListenMute,
	}
	
	for _, addr := range addresses {
		if err := m.oscClient.Send(addr, int32(trackID)); err != nil {
			return err
		}
	}
	
	return nil
}

// SubscribeToClip subscribes to all properties of a clip
func (m *Manager) SubscribeToClip(trackID, clipID int) error {
	m.logger.Debug("Subscribing to clip", "trackId", trackID, "clipId", clipID)
	
	addresses := []string{
		osc.AddrClipStartListenName,
		osc.AddrClipStartListenIsPlaying,
		osc.AddrClipStartListenPlayingPosition,
	}
	
	for _, addr := range addresses {
		if err := m.oscClient.Send(addr, int32(trackID), int32(clipID)); err != nil {
			return err
		}
	}
	
	return nil
}


package sync

import (
	"context"
	"fmt"
	"log/slog"
	"time"

	"github.com/abnuk/ableton-osc-client/internal/osc"
	"github.com/abnuk/ableton-osc-client/internal/state"
)

// Initializer handles initial state synchronization with Ableton Live
type Initializer struct {
	oscClient *osc.Client
	stateManager *state.Manager
	logger    *slog.Logger
}

// NewInitializer creates a new Initializer
func NewInitializer(oscClient *osc.Client, stateManager *state.Manager, logger *slog.Logger) *Initializer {
	return &Initializer{
		oscClient:    oscClient,
		stateManager: stateManager,
		logger:       logger,
	}
}

// Initialize fetches the complete state from Ableton Live
func (i *Initializer) Initialize(ctx context.Context) error {
	i.logger.Info("Starting initial state synchronization...")
	
	// Fetch song properties
	if err := i.fetchSongProperties(); err != nil {
		return fmt.Errorf("failed to fetch song properties: %w", err)
	}
	
	// Fetch tracks
	numTracks, err := i.fetchNumTracks()
	if err != nil {
		return fmt.Errorf("failed to fetch number of tracks: %w", err)
	}
	
	i.logger.Info("Fetching tracks", "count", numTracks)
	
	// Fetch each track's properties, clips, and devices
	for trackID := 0; trackID < numTracks; trackID++ {
		if err := i.fetchTrack(trackID); err != nil {
			i.logger.Warn("Failed to fetch track", "trackId", trackID, "error", err)
			continue
		}
		
		// Fetch clips for this track
		if err := i.fetchTrackClips(trackID); err != nil {
			i.logger.Warn("Failed to fetch clips for track", "trackId", trackID, "error", err)
		}
		
		// Fetch devices for this track
		if err := i.fetchTrackDevices(trackID); err != nil {
			i.logger.Warn("Failed to fetch devices for track", "trackId", trackID, "error", err)
		}
	}
	
	i.logger.Info("Initial state synchronization complete")
	return nil
}

// fetchSongProperties fetches all song properties
func (i *Initializer) fetchSongProperties() error {
	timeout := 500 * time.Millisecond
	
	// Tempo
	if msg, err := i.oscClient.SendAndWait(osc.AddrSongGetTempo, timeout); err == nil {
		if len(msg.Arguments) > 0 {
			if tempo, err := osc.ParseFloat(msg.Arguments[0]); err == nil {
				i.stateManager.UpdateSong(func(s *state.Song) { s.Tempo = tempo })
			}
		}
	}
	
	// Is Playing
	if msg, err := i.oscClient.SendAndWait(osc.AddrSongGetIsPlaying, timeout); err == nil {
		if len(msg.Arguments) > 0 {
			if isPlaying, err := osc.ParseBool(msg.Arguments[0]); err == nil {
				i.stateManager.UpdateSong(func(s *state.Song) { s.IsPlaying = isPlaying })
			}
		}
	}
	
	// Current Song Time
	if msg, err := i.oscClient.SendAndWait(osc.AddrSongGetCurrentSongTime, timeout); err == nil {
		if len(msg.Arguments) > 0 {
			if time, err := osc.ParseFloat(msg.Arguments[0]); err == nil {
				i.stateManager.UpdateSong(func(s *state.Song) { s.CurrentSongTime = time })
			}
		}
	}
	
	// Session Record
	if msg, err := i.oscClient.SendAndWait(osc.AddrSongGetSessionRecord, timeout); err == nil {
		if len(msg.Arguments) > 0 {
			if sessionRecord, err := osc.ParseBool(msg.Arguments[0]); err == nil {
				i.stateManager.UpdateSong(func(s *state.Song) { s.SessionRecord = sessionRecord })
			}
		}
	}
	
	// Metronome
	if msg, err := i.oscClient.SendAndWait(osc.AddrSongGetMetronome, timeout); err == nil {
		if len(msg.Arguments) > 0 {
			if metronome, err := osc.ParseBool(msg.Arguments[0]); err == nil {
				i.stateManager.UpdateSong(func(s *state.Song) { s.Metronome = metronome })
			}
		}
	}
	
	// Loop
	if msg, err := i.oscClient.SendAndWait(osc.AddrSongGetLoop, timeout); err == nil {
		if len(msg.Arguments) > 0 {
			if loop, err := osc.ParseBool(msg.Arguments[0]); err == nil {
				i.stateManager.UpdateSong(func(s *state.Song) { s.Loop = loop })
			}
		}
	}
	
	// Signature
	if msg, err := i.oscClient.SendAndWait(osc.AddrSongGetSignatureNumerator, timeout); err == nil {
		if len(msg.Arguments) > 0 {
			if num, err := osc.ParseInt32(msg.Arguments[0]); err == nil {
				i.stateManager.UpdateSong(func(s *state.Song) { s.SignatureNumerator = num })
			}
		}
	}
	
	if msg, err := i.oscClient.SendAndWait(osc.AddrSongGetSignatureDenominator, timeout); err == nil {
		if len(msg.Arguments) > 0 {
			if denom, err := osc.ParseInt32(msg.Arguments[0]); err == nil {
				i.stateManager.UpdateSong(func(s *state.Song) { s.SignatureDenominator = denom })
			}
		}
	}
	
	return nil
}

// fetchNumTracks fetches the number of tracks
func (i *Initializer) fetchNumTracks() (int, error) {
	msg, err := i.oscClient.SendAndWait(osc.AddrSongGetNumTracks, 1*time.Second)
	if err != nil {
		return 0, err
	}
	
	if len(msg.Arguments) > 0 {
		return osc.ParseInt32(msg.Arguments[0])
	}
	
	return 0, fmt.Errorf("invalid response")
}

// fetchTrack fetches a single track's properties
func (i *Initializer) fetchTrack(trackID int) error {
	track := state.NewTrack(trackID)
	timeout := 500 * time.Millisecond
	
	// Name
	if msg, err := i.oscClient.SendAndWait(osc.AddrTrackGetName, timeout, int32(trackID)); err == nil {
		if len(msg.Arguments) > 1 {
			if name, err := osc.ParseString(msg.Arguments[1]); err == nil {
				track.Name = name
			}
		}
	}
	
	// Color
	if msg, err := i.oscClient.SendAndWait(osc.AddrTrackGetColor, timeout, int32(trackID)); err == nil {
		if len(msg.Arguments) > 1 {
			if color, err := osc.ParseInt32(msg.Arguments[1]); err == nil {
				track.Color = color
			}
		}
	}
	
	// Volume
	if msg, err := i.oscClient.SendAndWait(osc.AddrTrackGetVolume, timeout, int32(trackID)); err == nil {
		if len(msg.Arguments) > 1 {
			if volume, err := osc.ParseFloat(msg.Arguments[1]); err == nil {
				track.Volume = volume
			}
		}
	}
	
	// Panning
	if msg, err := i.oscClient.SendAndWait(osc.AddrTrackGetPanning, timeout, int32(trackID)); err == nil {
		if len(msg.Arguments) > 1 {
			if panning, err := osc.ParseFloat(msg.Arguments[1]); err == nil {
				track.Panning = panning
			}
		}
	}
	
	// Mute
	if msg, err := i.oscClient.SendAndWait(osc.AddrTrackGetMute, timeout, int32(trackID)); err == nil {
		if len(msg.Arguments) > 1 {
			if mute, err := osc.ParseBool(msg.Arguments[1]); err == nil {
				track.Mute = mute
			}
		}
	}
	
	// Solo
	if msg, err := i.oscClient.SendAndWait(osc.AddrTrackGetSolo, timeout, int32(trackID)); err == nil {
		if len(msg.Arguments) > 1 {
			if solo, err := osc.ParseBool(msg.Arguments[1]); err == nil {
				track.Solo = solo
			}
		}
	}
	
	// Arm
	if msg, err := i.oscClient.SendAndWait(osc.AddrTrackGetArm, timeout, int32(trackID)); err == nil {
		if len(msg.Arguments) > 1 {
			if arm, err := osc.ParseBool(msg.Arguments[1]); err == nil {
				track.Arm = arm
			}
		}
	}
	
	i.stateManager.AddTrack(track)
	i.logger.Debug("Fetched track", "trackId", trackID, "name", track.Name)
	
	return nil
}

// fetchTrackClips fetches all clips for a track
func (i *Initializer) fetchTrackClips(trackID int) error {
	// Check each clip slot (typical Live set has 8 scenes, but check more)
	maxClips := 16
	timeout := 300 * time.Millisecond
	
	for clipID := 0; clipID < maxClips; clipID++ {
		// Check if clip exists
		msg, err := i.oscClient.SendAndWait(osc.AddrClipSlotGetHasClip, timeout, int32(trackID), int32(clipID))
		if err != nil {
			continue
		}
		
		if len(msg.Arguments) < 3 {
			continue
		}
		
		hasClip, err := osc.ParseBool(msg.Arguments[2])
		if err != nil || !hasClip {
			continue
		}
		
		// Fetch clip properties
		if err := i.fetchClip(trackID, clipID); err != nil {
			i.logger.Warn("Failed to fetch clip", "trackId", trackID, "clipId", clipID, "error", err)
		}
	}
	
	return nil
}

// fetchClip fetches a single clip's properties
func (i *Initializer) fetchClip(trackID, clipID int) error {
	clip := state.NewClip(trackID, clipID)
	timeout := 300 * time.Millisecond
	
	// Name
	if msg, err := i.oscClient.SendAndWait(osc.AddrClipGetName, timeout, int32(trackID), int32(clipID)); err == nil {
		if len(msg.Arguments) > 2 {
			if name, err := osc.ParseString(msg.Arguments[2]); err == nil {
				clip.Name = name
			}
		}
	}
	
	// Length
	if msg, err := i.oscClient.SendAndWait(osc.AddrClipGetLength, timeout, int32(trackID), int32(clipID)); err == nil {
		if len(msg.Arguments) > 2 {
			if length, err := osc.ParseFloat(msg.Arguments[2]); err == nil {
				clip.Length = length
			}
		}
	}
	
	// Is Playing
	if msg, err := i.oscClient.SendAndWait(osc.AddrClipGetIsPlaying, timeout, int32(trackID), int32(clipID)); err == nil {
		if len(msg.Arguments) > 2 {
			if isPlaying, err := osc.ParseBool(msg.Arguments[2]); err == nil {
				clip.IsPlaying = isPlaying
			}
		}
	}
	
	// Color
	if msg, err := i.oscClient.SendAndWait(osc.AddrClipGetColor, timeout, int32(trackID), int32(clipID)); err == nil {
		if len(msg.Arguments) > 2 {
			if color, err := osc.ParseInt32(msg.Arguments[2]); err == nil {
				clip.Color = color
			}
		}
	}
	
	i.stateManager.AddClip(trackID, clipID, clip)
	i.logger.Debug("Fetched clip", "trackId", trackID, "clipId", clipID, "name", clip.Name)
	
	return nil
}

// fetchTrackDevices fetches all devices for a track
func (i *Initializer) fetchTrackDevices(trackID int) error {
	timeout := 500 * time.Millisecond
	
	// Get number of devices
	msg, err := i.oscClient.SendAndWait(osc.AddrTrackGetNumDevices, timeout, int32(trackID))
	if err != nil {
		return err
	}
	
	if len(msg.Arguments) < 2 {
		return nil
	}
	
	numDevices, err := osc.ParseInt32(msg.Arguments[1])
	if err != nil {
		return err
	}
	
	// Fetch each device
	for deviceID := 0; deviceID < numDevices; deviceID++ {
		if err := i.fetchDevice(trackID, deviceID); err != nil {
			i.logger.Warn("Failed to fetch device", "trackId", trackID, "deviceId", deviceID, "error", err)
		}
	}
	
	return nil
}

// fetchDevice fetches a single device's properties
func (i *Initializer) fetchDevice(trackID, deviceID int) error {
	device := state.NewDevice(trackID, deviceID)
	timeout := 500 * time.Millisecond
	
	// Name
	if msg, err := i.oscClient.SendAndWait(osc.AddrDeviceGetName, timeout, int32(trackID), int32(deviceID)); err == nil {
		if len(msg.Arguments) > 2 {
			if name, err := osc.ParseString(msg.Arguments[2]); err == nil {
				device.Name = name
			}
		}
	}
	
	// Type
	if msg, err := i.oscClient.SendAndWait(osc.AddrDeviceGetType, timeout, int32(trackID), int32(deviceID)); err == nil {
		if len(msg.Arguments) > 2 {
			if deviceType, err := osc.ParseInt32(msg.Arguments[2]); err == nil {
				device.Type = deviceType
			}
		}
	}
	
	// Class Name
	if msg, err := i.oscClient.SendAndWait(osc.AddrDeviceGetClassName, timeout, int32(trackID), int32(deviceID)); err == nil {
		if len(msg.Arguments) > 2 {
			if className, err := osc.ParseString(msg.Arguments[2]); err == nil {
				device.ClassName = className
			}
		}
	}
	
	// Fetch parameters
	if err := i.fetchDeviceParameters(device, trackID, deviceID); err != nil {
		i.logger.Warn("Failed to fetch device parameters", "trackId", trackID, "deviceId", deviceID, "error", err)
	}
	
	i.stateManager.AddDevice(trackID, device)
	i.logger.Debug("Fetched device", "trackId", trackID, "deviceId", deviceID, "name", device.Name)
	
	return nil
}

// fetchDeviceParameters fetches all parameters for a device
func (i *Initializer) fetchDeviceParameters(device *state.Device, trackID, deviceID int) error {
	timeout := 500 * time.Millisecond
	
	// Get parameter names
	msg, err := i.oscClient.SendAndWait(osc.AddrDeviceGetParametersName, timeout, int32(trackID), int32(deviceID))
	if err != nil {
		return err
	}
	
	if len(msg.Arguments) < 3 {
		return nil
	}
	
	// Arguments are: trackID, deviceID, name1, name2, ...
	paramNames := make([]string, 0)
	for i := 2; i < len(msg.Arguments); i++ {
		if name, err := osc.ParseString(msg.Arguments[i]); err == nil {
			paramNames = append(paramNames, name)
		}
	}
	
	// Get parameter values
	msg, err = i.oscClient.SendAndWait(osc.AddrDeviceGetParametersValue, timeout, int32(trackID), int32(deviceID))
	if err != nil {
		return err
	}
	
	paramValues := make([]float64, 0)
	if len(msg.Arguments) > 2 {
		for i := 2; i < len(msg.Arguments); i++ {
			if value, err := osc.ParseFloat(msg.Arguments[i]); err == nil {
				paramValues = append(paramValues, value)
			}
		}
	}
	
	// Create parameter objects
	params := make([]*state.DeviceParameter, 0, len(paramNames))
	for idx, name := range paramNames {
		param := &state.DeviceParameter{
			Index: idx,
			Name:  name,
		}
		if idx < len(paramValues) {
			param.Value = paramValues[idx]
		}
		params = append(params, param)
	}
	
	device.SetParameters(params)
	
	return nil
}


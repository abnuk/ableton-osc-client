package sync

import (
	"log/slog"

	"github.com/abnuk/ableton-osc-client/internal/osc"
	"github.com/abnuk/ableton-osc-client/internal/state"
)

// SubscriptionSetup sets up initial OSC subscriptions
type SubscriptionSetup struct {
	oscClient    *osc.Client
	stateManager *state.Manager
	logger       *slog.Logger
}

// NewSubscriptionSetup creates a new SubscriptionSetup
func NewSubscriptionSetup(oscClient *osc.Client, stateManager *state.Manager, logger *slog.Logger) *SubscriptionSetup {
	return &SubscriptionSetup{
		oscClient:    oscClient,
		stateManager: stateManager,
		logger:       logger,
	}
}

// SetupSongSubscriptions sets up subscriptions for song properties
func (s *SubscriptionSetup) SetupSongSubscriptions() error {
	s.logger.Info("Setting up song property subscriptions")
	
	// Subscribe to tempo changes
	if err := s.oscClient.Send(osc.AddrSongStartListenTempo); err != nil {
		return err
	}
	
	// Subscribe to playing state changes
	if err := s.oscClient.Send(osc.AddrSongStartListenIsPlaying); err != nil {
		return err
	}
	
	// Subscribe to current time changes
	if err := s.oscClient.Send(osc.AddrSongStartListenCurrentTime); err != nil {
		return err
	}
	
	return nil
}

// SetupTrackSubscriptions sets up subscriptions for a track's properties
func (s *SubscriptionSetup) SetupTrackSubscriptions(trackID int) error {
	s.logger.Debug("Setting up track subscriptions", "trackId", trackID)
	
	// Subscribe to track name changes
	if err := s.oscClient.Send(osc.AddrTrackStartListenName, int32(trackID)); err != nil {
		return err
	}
	
	// Subscribe to track volume changes
	if err := s.oscClient.Send(osc.AddrTrackStartListenVolume, int32(trackID)); err != nil {
		return err
	}
	
	// Subscribe to track mute changes
	if err := s.oscClient.Send(osc.AddrTrackStartListenMute, int32(trackID)); err != nil {
		return err
	}
	
	return nil
}

// SetupClipSubscriptions sets up subscriptions for a clip's properties
func (s *SubscriptionSetup) SetupClipSubscriptions(trackID, clipID int) error {
	s.logger.Debug("Setting up clip subscriptions", "trackId", trackID, "clipId", clipID)
	
	// Subscribe to clip name changes
	if err := s.oscClient.Send(osc.AddrClipStartListenName, int32(trackID), int32(clipID)); err != nil {
		return err
	}
	
	// Subscribe to clip playing state changes
	if err := s.oscClient.Send(osc.AddrClipStartListenIsPlaying, int32(trackID), int32(clipID)); err != nil {
		return err
	}
	
	// Subscribe to clip playing position changes
	if err := s.oscClient.Send(osc.AddrClipStartListenPlayingPosition, int32(trackID), int32(clipID)); err != nil {
		return err
	}
	
	return nil
}

// SetupAllSubscriptions sets up all initial subscriptions
func (s *SubscriptionSetup) SetupAllSubscriptions() error {
	// Setup song subscriptions
	if err := s.SetupSongSubscriptions(); err != nil {
		return err
	}
	
	// Setup subscriptions for all existing tracks
	tracks := s.stateManager.GetTracks()
	for _, track := range tracks {
		if err := s.SetupTrackSubscriptions(track.ID); err != nil {
			s.logger.Warn("Failed to setup track subscriptions", "trackId", track.ID, "error", err)
		}
		
		// Setup subscriptions for all clips in the track
		for clipID := range track.Clips {
			if err := s.SetupClipSubscriptions(track.ID, clipID); err != nil {
				s.logger.Warn("Failed to setup clip subscriptions", "trackId", track.ID, "clipId", clipID, "error", err)
			}
		}
	}
	
	s.logger.Info("All subscriptions set up successfully")
	return nil
}


package osc

import (
	"fmt"
)

// OSC Address constants for AbletonOSC API
const (
	// Application
	AddrTest                = "/live/test"
	AddrApplicationVersion  = "/live/application/get/version"
	
	// Song methods
	AddrSongStartPlaying    = "/live/song/start_playing"
	AddrSongStopPlaying     = "/live/song/stop_playing"
	AddrSongContinuePlaying = "/live/song/continue_playing"
	AddrSongCreateAudioTrack = "/live/song/create_audio_track"
	AddrSongCreateMIDITrack  = "/live/song/create_midi_track"
	AddrSongDeleteTrack      = "/live/song/delete_track"
	
	// Song properties - getters
	AddrSongGetTempo              = "/live/song/get/tempo"
	AddrSongGetIsPlaying          = "/live/song/get/is_playing"
	AddrSongGetCurrentSongTime    = "/live/song/get/current_song_time"
	AddrSongGetSessionRecord      = "/live/song/get/session_record"
	AddrSongGetArrangementOverdub = "/live/song/get/arrangement_overdub"
	AddrSongGetMetronome          = "/live/song/get/metronome"
	AddrSongGetLoop               = "/live/song/get/loop"
	AddrSongGetLoopStart          = "/live/song/get/loop_start"
	AddrSongGetLoopLength         = "/live/song/get/loop_length"
	AddrSongGetNumTracks          = "/live/song/get/num_tracks"
	AddrSongGetNumScenes          = "/live/song/get/num_scenes"
	AddrSongGetTrackNames         = "/live/song/get/track_names"
	AddrSongGetSignatureNumerator = "/live/song/get/signature_numerator"
	AddrSongGetSignatureDenominator = "/live/song/get/signature_denominator"
	
	// Song properties - setters
	AddrSongSetTempo = "/live/song/set/tempo"
	
	// Song listeners
	AddrSongStartListenTempo       = "/live/song/start_listen/tempo"
	AddrSongStartListenIsPlaying   = "/live/song/start_listen/is_playing"
	AddrSongStartListenCurrentTime = "/live/song/start_listen/current_song_time"
	
	// Track properties - getters (append track index)
	AddrTrackGetName     = "/live/track/get/name"
	AddrTrackGetColor    = "/live/track/get/color"
	AddrTrackGetVolume   = "/live/track/get/volume"
	AddrTrackGetPanning  = "/live/track/get/panning"
	AddrTrackGetMute     = "/live/track/get/mute"
	AddrTrackGetSolo     = "/live/track/get/solo"
	AddrTrackGetArm      = "/live/track/get/arm"
	AddrTrackGetNumDevices = "/live/track/get/num_devices"
	
	// Track properties - setters
	AddrTrackSetVolume  = "/live/track/set/volume"
	AddrTrackSetMute    = "/live/track/set/mute"
	
	// Track listeners
	AddrTrackStartListenName   = "/live/track/start_listen/name"
	AddrTrackStartListenVolume = "/live/track/start_listen/volume"
	AddrTrackStartListenMute   = "/live/track/start_listen/mute"
	
	// Track device properties
	AddrTrackGetDevicesName = "/live/track/get/devices/name"
	AddrTrackGetDevicesType = "/live/track/get/devices/type"
	
	// Clip Slot
	AddrClipSlotGetHasClip = "/live/clip_slot/get/has_clip"
	AddrClipSlotFire       = "/live/clip_slot/fire"
	
	// Clip properties - getters (append track index, clip index)
	AddrClipGetName           = "/live/clip/get/name"
	AddrClipGetLength         = "/live/clip/get/length"
	AddrClipGetIsPlaying      = "/live/clip/get/is_playing"
	AddrClipGetIsRecording    = "/live/clip/get/is_recording"
	AddrClipGetPlayingPosition = "/live/clip/get/playing_position"
	AddrClipGetLoopStart      = "/live/clip/get/loop_start"
	AddrClipGetLoopEnd        = "/live/clip/get/loop_end"
	AddrClipGetColor          = "/live/clip/get/color"
	
	// Clip methods
	AddrClipFire = "/live/clip/fire"
	AddrClipStop = "/live/clip/stop"
	
	// Clip listeners
	AddrClipStartListenName           = "/live/clip/start_listen/name"
	AddrClipStartListenIsPlaying      = "/live/clip/start_listen/is_playing"
	AddrClipStartListenPlayingPosition = "/live/clip/start_listen/playing_position"
	
	// Device properties
	AddrDeviceGetName              = "/live/device/get/name"
	AddrDeviceGetType              = "/live/device/get/type"
	AddrDeviceGetClassName         = "/live/device/get/class_name"
	AddrDeviceGetNumParameters     = "/live/device/get/num_parameters"
	AddrDeviceGetParametersName    = "/live/device/get/parameters/name"
	AddrDeviceGetParametersValue   = "/live/device/get/parameters/value"
	AddrDeviceGetParameterValue    = "/live/device/get/parameter/value"
	AddrDeviceSetParameterValue    = "/live/device/set/parameter/value"
	
	// Device listeners
	AddrDeviceStartListenParameterValue = "/live/device/start_listen/parameter/value"
)

// MessageBuilder provides helper methods for building OSC messages
type MessageBuilder struct{}

// NewMessageBuilder creates a new MessageBuilder
func NewMessageBuilder() *MessageBuilder {
	return &MessageBuilder{}
}

// Track methods with track index
func (mb *MessageBuilder) TrackAddress(base string, trackIndex int) string {
	return base
}

func (mb *MessageBuilder) TrackArgs(trackIndex int) []interface{} {
	return []interface{}{int32(trackIndex)}
}

// Clip methods with track and clip index
func (mb *MessageBuilder) ClipAddress(base string, trackIndex, clipIndex int) string {
	return base
}

func (mb *MessageBuilder) ClipArgs(trackIndex, clipIndex int) []interface{} {
	return []interface{}{int32(trackIndex), int32(clipIndex)}
}

// Device methods with track and device index
func (mb *MessageBuilder) DeviceAddress(base string, trackIndex, deviceIndex int) string {
	return base
}

func (mb *MessageBuilder) DeviceArgs(trackIndex, deviceIndex int) []interface{} {
	return []interface{}{int32(trackIndex), int32(deviceIndex)}
}

// Device parameter methods with track, device, and parameter index
func (mb *MessageBuilder) DeviceParameterArgs(trackIndex, deviceIndex, paramIndex int) []interface{} {
	return []interface{}{int32(trackIndex), int32(deviceIndex), int32(paramIndex)}
}

// ParseInt32 safely parses an int32 from OSC message arguments
func ParseInt32(arg interface{}) (int, error) {
	switch v := arg.(type) {
	case int32:
		return int(v), nil
	case int64:
		return int(v), nil
	case int:
		return v, nil
	case float32:
		return int(v), nil
	case float64:
		return int(v), nil
	default:
		return 0, fmt.Errorf("cannot parse %T as int", arg)
	}
}

// ParseFloat safely parses a float from OSC message arguments
func ParseFloat(arg interface{}) (float64, error) {
	switch v := arg.(type) {
	case float32:
		return float64(v), nil
	case float64:
		return v, nil
	case int32:
		return float64(v), nil
	case int64:
		return float64(v), nil
	case int:
		return float64(v), nil
	default:
		return 0, fmt.Errorf("cannot parse %T as float", arg)
	}
}

// ParseBool safely parses a bool from OSC message arguments
func ParseBool(arg interface{}) (bool, error) {
	switch v := arg.(type) {
	case bool:
		return v, nil
	case int32:
		return v != 0, nil
	case int64:
		return v != 0, nil
	case int:
		return v != 0, nil
	case float32:
		return v != 0, nil
	case float64:
		return v != 0, nil
	default:
		return false, fmt.Errorf("cannot parse %T as bool", arg)
	}
}

// ParseString safely parses a string from OSC message arguments
func ParseString(arg interface{}) (string, error) {
	switch v := arg.(type) {
	case string:
		return v, nil
	default:
		return "", fmt.Errorf("cannot parse %T as string", arg)
	}
}


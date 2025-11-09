# Ableton OSC Client

A Go-based REST API and WebSocket bridge for Ableton Live, using AbletonOSC for communication.

## Features

- 🎵 Full state synchronization with Ableton Live
- 🔄 Real-time WebSocket events for state changes
- 🌐 REST API for querying Live set state
- 🎯 Dynamic subscription to tracks, clips, and devices
- 🖥️ Cross-platform support (macOS, Windows)
- 🧹 Clean, maintainable Go code with interfaces and dependency injection

## Prerequisites

1. **Ableton Live 11+** with **AbletonOSC** installed
   - Follow installation instructions at: https://github.com/ideoforms/AbletonOSC
   - AbletonOSC must be configured as a Control Surface in Live
   
2. **Go 1.21+** for building from source

## Installation

### From Source

```bash
# Clone the repository
git clone https://github.com/abnuk/ableton-osc-client
cd ableton-osc-client

# Install dependencies
go mod download

# Build for your platform
make build

# Or build for all platforms
make build-all
```

### Configuration

Copy `.env.example` to `.env` and adjust settings if needed:

```bash
cp .env.example .env
```

Default configuration works with standard AbletonOSC setup.

## Usage

1. **Start Ableton Live** with AbletonOSC enabled
2. **Run the server**:

```bash
# From source
go run cmd/server/main.go

# Or using the built binary
./bin/ableton-osc-client
```

3. The server will:
   - Connect to AbletonOSC on UDP ports 11000/11001
   - Fetch complete state from Ableton Live
   - Start REST API on `http://localhost:8080`
   - Start WebSocket server on `ws://localhost:8080/ws`

## API Documentation

### REST Endpoints

#### Get Full State
```
GET /api/state
```
Returns complete snapshot of Ableton Live state (song, tracks, clips, devices).

#### Get Song Info
```
GET /api/song
```
Returns song properties (tempo, playing status, recording, etc.).

#### Get All Tracks
```
GET /api/tracks
```
Returns all tracks with their properties.

#### Get Single Track
```
GET /api/tracks/:id
```
Returns specific track with clips and devices.

#### Get Clip
```
GET /api/tracks/:trackId/clips/:clipId
```
Returns specific clip details.

#### Health Check
```
GET /health
```
Returns server health status.

### WebSocket Events

Connect to `ws://localhost:8080/ws` to receive real-time events.

#### Event Format
```json
{
  "type": "track.name.changed",
  "trackId": 0,
  "value": "New Track Name",
  "timestamp": "2024-01-15T10:30:00Z"
}
```

#### Event Types

**Song Events:**
- `song.tempo.changed`
- `song.is_playing.changed`
- `song.session_record.changed`
- `song.current_song_time.changed`
- etc.

**Track Events:**
- `track.added`
- `track.deleted`
- `track.name.changed`
- `track.volume.changed`
- `track.mute.changed`
- `track.solo.changed`
- etc.

**Clip Events:**
- `clip.added`
- `clip.deleted`
- `clip.name.changed`
- `clip.is_playing.changed`
- `clip.playing_position.changed`
- etc.

**Device Events:**
- `device.added`
- `device.deleted`
- `device.parameter.changed`
- etc.

## Architecture

The application follows clean architecture principles:

- **OSC Layer**: Handles bidirectional communication with AbletonOSC
- **State Manager**: Thread-safe in-memory state with RWMutex
- **Subscription Manager**: Dynamic OSC subscriptions for new entities
- **REST API**: HTTP endpoints for querying state
- **WebSocket Hub**: Real-time event broadcasting
- **Sync Engine**: Initial state fetch and synchronization

## Development

### Build Commands

```bash
# Build for current platform
make build

# Build for macOS
make build-darwin

# Build for Windows
make build-windows

# Build for all platforms
make build-all

# Run tests
make test

# Clean build artifacts
make clean
```

### Project Structure

```
.
├── cmd/
│   └── server/          # Application entry point
├── internal/
│   ├── api/             # REST API handlers
│   ├── osc/             # OSC client and message handling
│   ├── state/           # State models and manager
│   ├── subscription/    # Dynamic subscription engine
│   ├── sync/            # Initial state synchronization
│   └── websocket/       # WebSocket hub and broadcasting
├── go.mod
├── Makefile
└── README.md
```

## Contributing

Contributions are welcome! Please follow Go best practices and ensure all tests pass.

## License

MIT License

## Acknowledgments

Built on top of [AbletonOSC](https://github.com/ideoforms/AbletonOSC) by ideoforms.


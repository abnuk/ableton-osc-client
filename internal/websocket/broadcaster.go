package websocket

import (
	"log/slog"

	"github.com/abnuk/ableton-osc-client/internal/state"
)

// Broadcaster listens to state changes and broadcasts them via WebSocket
type Broadcaster struct {
	hub          *Hub
	stateManager *state.Manager
	logger       *slog.Logger
}

// NewBroadcaster creates a new Broadcaster
func NewBroadcaster(hub *Hub, stateManager *state.Manager, logger *slog.Logger) *Broadcaster {
	return &Broadcaster{
		hub:          hub,
		stateManager: stateManager,
		logger:       logger,
	}
}

// Start begins broadcasting state changes
func (b *Broadcaster) Start() {
	b.logger.Info("Starting WebSocket broadcaster")
	
	// Register as event listener
	b.stateManager.AddEventListener(b.handleEvent)
}

// handleEvent broadcasts state change events to WebSocket clients
func (b *Broadcaster) handleEvent(event state.Event) {
	b.logger.Debug("Broadcasting event", "type", event.Type)
	b.hub.Broadcast(event)
}


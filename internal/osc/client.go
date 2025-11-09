package osc

import (
	"context"
	"fmt"
	"log/slog"
	"sync"
	"time"

	"github.com/hypebeast/go-osc/osc"
)

// Client handles OSC communication with AbletonOSC
type Client struct {
	host        string
	sendPort    int
	receivePort int
	
	client   *osc.Client
	server   *osc.Server
	
	handlers map[string]MessageHandler
	mu       sync.RWMutex
	
	logger *slog.Logger
}

// MessageHandler is a function that processes incoming OSC messages
type MessageHandler func(msg *osc.Message)

// NewClient creates a new OSC client
func NewClient(host string, sendPort, receivePort int, logger *slog.Logger) *Client {
	return &Client{
		host:        host,
		sendPort:    sendPort,
		receivePort: receivePort,
		handlers:    make(map[string]MessageHandler),
		logger:      logger,
	}
}

// Start begins listening for OSC messages
func (c *Client) Start(ctx context.Context) error {
	// Create OSC client for sending
	c.client = osc.NewClient(c.host, c.sendPort)
	
	// Create OSC server for receiving
	addr := fmt.Sprintf(":%d", c.receivePort)
	c.server = &osc.Server{Addr: addr}
	
	// Set up dispatcher
	dispatcher := osc.NewStandardDispatcher()
	dispatcher.AddMsgHandler("*", func(msg *osc.Message) {
		c.handleMessage(msg)
	})
	c.server.Dispatcher = dispatcher
	
	c.logger.Info("Starting OSC listener", "port", c.receivePort)
	
	// Start server in goroutine
	errChan := make(chan error, 1)
	go func() {
		if err := c.server.ListenAndServe(); err != nil {
			errChan <- fmt.Errorf("OSC server error: %w", err)
		}
	}()
	
	// Wait a bit to ensure server is up
	select {
	case err := <-errChan:
		return err
	case <-time.After(100 * time.Millisecond):
		// Server started successfully
	}
	
	// Test connection
	if err := c.TestConnection(); err != nil {
		return fmt.Errorf("failed to connect to AbletonOSC: %w", err)
	}
	
	c.logger.Info("OSC client started successfully")
	return nil
}

// Stop closes the OSC client
func (c *Client) Stop() error {
	c.logger.Info("Stopping OSC client")
	if c.server != nil {
		// Note: The go-osc Server doesn't expose a Close method
		// The server will be cleaned up when the program exits
		c.logger.Info("OSC server stopped")
	}
	return nil
}

// Send sends an OSC message
func (c *Client) Send(address string, args ...interface{}) error {
	msg := osc.NewMessage(address)
	for _, arg := range args {
		msg.Append(arg)
	}
	
	c.logger.Debug("Sending OSC message", "address", address, "args", args)
	return c.client.Send(msg)
}

// SendAndWait sends an OSC message and waits for a response
func (c *Client) SendAndWait(address string, timeout time.Duration, args ...interface{}) (*osc.Message, error) {
	responseChan := make(chan *osc.Message, 1)
	
	// Register temporary handler
	handler := func(msg *osc.Message) {
		select {
		case responseChan <- msg:
		default:
		}
	}
	c.AddHandler(address, handler)
	defer c.RemoveHandler(address)
	
	// Send message
	if err := c.Send(address, args...); err != nil {
		return nil, err
	}
	
	// Wait for response
	select {
	case msg := <-responseChan:
		return msg, nil
	case <-time.After(timeout):
		return nil, fmt.Errorf("timeout waiting for response to %s", address)
	}
}

// AddHandler registers a handler for a specific OSC address
func (c *Client) AddHandler(address string, handler MessageHandler) {
	c.mu.Lock()
	defer c.mu.Unlock()
	c.handlers[address] = handler
}

// RemoveHandler removes a handler for a specific OSC address
func (c *Client) RemoveHandler(address string) {
	c.mu.Lock()
	defer c.mu.Unlock()
	delete(c.handlers, address)
}

// handleMessage dispatches incoming OSC messages to registered handlers
func (c *Client) handleMessage(msg *osc.Message) {
	c.logger.Debug("Received OSC message", "address", msg.Address, "args", msg.Arguments)
	
	c.mu.RLock()
	handler, exists := c.handlers[msg.Address]
	c.mu.RUnlock()
	
	if exists {
		handler(msg)
	}
}

// TestConnection tests the connection to AbletonOSC
func (c *Client) TestConnection() error {
	responseChan := make(chan bool, 1)
	
	handler := func(msg *osc.Message) {
		if len(msg.Arguments) > 0 && msg.Arguments[0] == "ok" {
			responseChan <- true
		}
	}
	
	c.AddHandler("/live/test", handler)
	defer c.RemoveHandler("/live/test")
	
	if err := c.Send("/live/test"); err != nil {
		return err
	}
	
	select {
	case <-responseChan:
		c.logger.Info("Successfully connected to AbletonOSC")
		return nil
	case <-time.After(2 * time.Second):
		return fmt.Errorf("no response from AbletonOSC - ensure it's running in Ableton Live")
	}
}

// GetApplicationVersion queries Ableton Live's version
func (c *Client) GetApplicationVersion() (major, minor int, err error) {
	responseChan := make(chan *osc.Message, 1)
	
	handler := func(msg *osc.Message) {
		responseChan <- msg
	}
	
	c.AddHandler("/live/application/get/version", handler)
	defer c.RemoveHandler("/live/application/get/version")
	
	if err := c.Send("/live/application/get/version"); err != nil {
		return 0, 0, err
	}
	
	select {
	case msg := <-responseChan:
		if len(msg.Arguments) >= 2 {
			major = int(msg.Arguments[0].(int32))
			minor = int(msg.Arguments[1].(int32))
			return major, minor, nil
		}
		return 0, 0, fmt.Errorf("invalid response format")
	case <-time.After(2 * time.Second):
		return 0, 0, fmt.Errorf("timeout waiting for version")
	}
}


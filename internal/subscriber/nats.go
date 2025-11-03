package subscriber

import (
	"context"
	"encoding/json"
	"fmt"
	"log"
	"time"

	"github.com/nats-io/nats.go"

	"github.com/danielmichaels/clog-store/internal/config"
	"github.com/danielmichaels/clog-store/internal/store"
)

const (
	// Subject is the wildcard pattern for all Claude events
	Subject = "claude.>"
	// ReconnectWait is the time to wait between reconnection attempts
	ReconnectWait = 2 * time.Second
	// MaxReconnects is the maximum number of reconnection attempts (-1 = unlimited)
	MaxReconnects = -1
)

// Subscriber handles NATS subscriptions and message processing
type Subscriber struct {
	nc      *nats.Conn
	sub     *nats.Subscription
	store   *store.Store
	config  *config.Config
	verbose bool
}

// New creates a new Subscriber instance
func New(cfg *config.Config, st *store.Store) (*Subscriber, error) {
	return &Subscriber{
		store:   st,
		config:  cfg,
		verbose: cfg.Verbose,
	}, nil
}

// Connect establishes a connection to NATS with the configured authentication
func (s *Subscriber) Connect() error {
	opts := []nats.Option{
		nats.Name("clog-store"),
		nats.MaxReconnects(MaxReconnects),
		nats.ReconnectWait(ReconnectWait),
		nats.DisconnectErrHandler(func(nc *nats.Conn, err error) {
			if err != nil {
				log.Printf("Disconnected from NATS: %v", err)
			} else {
				log.Println("Disconnected from NATS")
			}
		}),
		nats.ReconnectHandler(func(nc *nats.Conn) {
			log.Printf("Reconnected to NATS at %s", nc.ConnectedUrl())
		}),
		nats.ClosedHandler(func(nc *nats.Conn) {
			log.Println("NATS connection closed")
		}),
	}

	// Add authentication options based on configuration
	if s.config.NATSCreds != "" {
		opts = append(opts, nats.UserCredentials(s.config.NATSCreds))
	} else if s.config.NATSUsername != "" && s.config.NATSPassword != "" {
		opts = append(opts, nats.UserInfo(s.config.NATSUsername, s.config.NATSPassword))
	} else if s.config.NATSToken != "" {
		opts = append(opts, nats.Token(s.config.NATSToken))
	} else if s.config.NATSNKey != "" {
		opt, err := nats.NkeyOptionFromSeed(s.config.NATSNKey)
		if err != nil {
			return fmt.Errorf("failed to create NKey option: %w", err)
		}
		opts = append(opts, opt)
	} else if s.config.NATSJWT != "" && s.config.NATSSeed != "" {
		opts = append(opts, nats.UserJWT(
			func() (string, error) {
				return s.config.NATSJWT, nil
			},
			func(nonce []byte) ([]byte, error) {
				return []byte(s.config.NATSSeed), nil
			},
		))
	}

	// Connect to NATS
	nc, err := nats.Connect(s.config.NATSUrl, opts...)
	if err != nil {
		return fmt.Errorf("failed to connect to NATS: %w", err)
	}

	s.nc = nc
	log.Printf("Connected to NATS at %s", nc.ConnectedUrl())

	return nil
}

// Subscribe starts subscribing to the Claude events subject
func (s *Subscriber) Subscribe(ctx context.Context) error {
	if s.nc == nil {
		return fmt.Errorf("not connected to NATS")
	}

	// Subscribe to the wildcard subject
	sub, err := s.nc.Subscribe(Subject, func(msg *nats.Msg) {
		if err := s.handleMessage(msg); err != nil {
			log.Printf("Error handling message: %v", err)
		}
	})
	if err != nil {
		return fmt.Errorf("failed to subscribe to %s: %w", Subject, err)
	}

	s.sub = sub
	log.Printf("Subscribed to %s", Subject)

	// Wait for context cancellation
	<-ctx.Done()

	return nil
}

// handleMessage processes a NATS message and stores it in the database
func (s *Subscriber) handleMessage(msg *nats.Msg) error {
	if s.verbose {
		log.Printf("Received message on subject: %s", msg.Subject)
	}

	// Parse the message
	var event store.EventMessage
	if err := json.Unmarshal(msg.Data, &event); err != nil {
		return fmt.Errorf("failed to unmarshal message: %w", err)
	}

	// Use the subject from the message if event field is empty
	if event.Event == "" {
		event.Event = msg.Subject
	}

	// Validate required fields
	if event.Message == "" {
		return fmt.Errorf("message field is required")
	}

	// Insert into database
	if err := s.store.InsertEvent(event); err != nil {
		return fmt.Errorf("failed to insert event: %w", err)
	}

	if s.verbose {
		log.Printf("Stored event: %s - %s", event.Event, event.Message)
	}

	return nil
}

// IsConnected returns true if connected to NATS
func (s *Subscriber) IsConnected() bool {
	return s.nc != nil && s.nc.IsConnected()
}

// Close gracefully shuts down the subscriber
func (s *Subscriber) Close() error {
	if s.sub != nil {
		if err := s.sub.Unsubscribe(); err != nil {
			log.Printf("Error unsubscribing: %v", err)
		}
	}

	if s.nc != nil {
		// Drain waits for all pending messages to be processed
		if err := s.nc.Drain(); err != nil {
			log.Printf("Error draining connection: %v", err)
		}
		s.nc.Close()
	}

	return nil
}

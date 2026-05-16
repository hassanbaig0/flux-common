package bus

import (
	"context"

	"github.com/hassanbaig0/flux-common/event"
)

// Bus is the interface all event bus implementations must satisfy.
type Bus interface {
	// Publish sends an event to the bus.
	Publish(ctx context.Context, e event.Event) error

	// Subscribe registers a handler for a given event type.
	// The handler is called in a goroutine for each received event.
	Subscribe(ctx context.Context, eventType event.Type, handler func(event.Event)) error

	// Close gracefully shuts down the bus connection.
	Close() error
}

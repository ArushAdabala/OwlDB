// Package sseinterface defines interfaces for handling subscriptions and server-sent events.
// The interfaces are EventManager and EventManagerFactory.
package sseinterface

import (
	"context"
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
)

// EventManager defines the methods for handling event updates and subscribers.
type EventManager interface {
	AddSubscriber(path string, channel chan string, ctx context.Context, token string, coll containers.DocumentContainer, w http.ResponseWriter) bool
	RemoveSubscriber(path string, channel chan string, ctx context.Context, token string) bool
	NotifyDocumentUpdate(path string, docData containers.DocContent)
	NotifyDocumentDelete(path string)
	ServeHTTP(w http.ResponseWriter, r *http.Request, path, token string, coll containers.DocumentContainer)
}

// EventManagerFactory defines the methods for creating an event manager.
type EventManagerFactory interface {
	CreateEventManager() EventManager
}

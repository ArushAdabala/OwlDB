package sseinterface

import (
	"context"
	"net/http"
)

type EventManager interface {
	AddSubscriber(path string, channel chan string, ctx context.Context, token string) bool
	RemoveSubscriber(path string, channel chan string, ctx context.Context, token string) bool
	IsSubscribed(path string) bool
	NotifyDocumentUpdate(path string, docData []byte)
	NotifyDocumentDelete(path string)
	ServeHTTP(w http.ResponseWriter, r *http.Request, path, token string)
}

type Subscriber interface {
	// Notify()
}

type SubscriberFactory interface {
	CreateSubscriber(channel chan string, writer writeFlusher) Subscriber
}

type EventManagerFactory interface {
	CreateEventManager() EventManager
}

type writeFlusher interface {
	http.ResponseWriter
	http.Flusher
}

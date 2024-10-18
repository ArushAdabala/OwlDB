package sseinterface

import (
	"context"
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
)

type EventManager interface {
	AddSubscriber(path string, channel chan string, ctx context.Context, token string) bool
	RemoveSubscriber(path string, channel chan string, ctx context.Context, token string) bool
	NotifyDocumentUpdate(path string, docData containers.DocContent)
	NotifyDocumentDelete(path string)
	ServeHTTP(w http.ResponseWriter, r *http.Request, path, token string)
}

type Subscriber interface {
}

type EventManagerFactory interface {
	CreateEventManager() EventManager
}

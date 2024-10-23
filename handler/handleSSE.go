// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth. handleSSE is a special
// handler for dealing with subscriptions.
package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

// A writeFlusher is a combined ResponseWriter and Flusher.
type writeFlusher interface {
	http.ResponseWriter
	http.Flusher
}

// A Subscriber is a representation of a user that is subscribed to a document or collection.
type Subscriber struct {
	channel chan string     // listen for updates on this channel
	token   string          // the identifier for the subscriber is their token
	ctx     context.Context // if the client closes their connection, the context is Done
}

// An EventManager is a manager of all subscribers to all documents and collections.
type EventManager struct {
	// The keys are the paths of the structure they're subscribed to, and the values are the tokens
	subscribers *skiplist.SkipList[string, []*Subscriber]
}

// An EventManagerFactory is a factory for creating EventManager instances.
type EventManagerFactory struct{}

// NewEventManagerFactory creates a new instance of EventManagerFactory. This should only be called once during set-up.
func NewEventManagerFactory() *EventManagerFactory {
	emf := &EventManagerFactory{}
	return emf
}

// CreateEventManager creates a new instance of EventManager. This should only be called once during set-up.
func (emf *EventManagerFactory) CreateEventManager() *EventManager {
	em := &EventManager{
		subscribers: skiplist.NewSkipList[string, []*Subscriber](16, 0.5),
	}
	return em
}

// notify is an internal helper function which sends the appropriate event data to all subscribers
// of a document or collection on their appropriate channels. It is called by the interface methods
// NotifyDocumentUpdate and NotifyDocumentDelete.
func (em *EventManager) notify(eventName string, subscriberpath, msgpath string, contents []byte, id int64) {
	// Create data based on event type
	var data string
	if eventName == "update" {
		data = string(contents)
	} else if eventName == "delete" {
		data = fmt.Sprintf("\"%s\"", msgpath)
	}

	// Build message with appropriate fields
	msg := fmt.Sprintf("event: %s\ndata: %s\nid: %d\n\n", eventName, data, id)
	_, exist := em.subscribers.Find(subscriberpath)
	slog.Info("There are subscribers", "subscribers exist", exist, "subscriber path", subscriberpath)
	if subs, exists := em.subscribers.Find(subscriberpath); exists { // Update subscribers if there are any
		slog.Info("Sending", "msg", msg)
		for _, sub := range subs {
			sub.channel <- msg
			slog.Info("Sending on channel to", "token", sub.token)
		}
		slog.Info("Finished sending notifications for", "message path", msgpath)
	} else {
		slog.Info("No data has been sent because there are currently no subscribers")
	}
}

// NotifyDocumentUpdate sets up notifications upon document creation, overwrites, or updates. This
// method calls notify for the document and containing collection with the event data set up for an update.
func (em *EventManager) NotifyDocumentUpdate(path string, docData containers.DocContent) {
	// Broadcast the update event to all subscribers
	eventID := time.Now().UnixMilli()
	marshalled, err := json.Marshal(docData)
	if err != nil {
		slog.Error("errored while marshalling doc contents in notify")
		return
	}
	em.notify("update", path, path, marshalled, eventID)
	containerPath := path[:strings.LastIndex(path, "/")+1]
	slog.Info("container's path in notify doc update", "container path", containerPath)
	em.notify("update", containerPath, path, marshalled, eventID)
}

// NotifyDocumentDelete sets up notifications upon document deletion. This method calls notify
// for the document and containing collection with the event data set up for a delete.
func (em *EventManager) NotifyDocumentDelete(path string) {
	// Broadcast the delete event to all subscribers
	deleteData, _ := json.Marshal(path)
	eventID := time.Now().UnixMilli()
	em.notify("delete", path, path, deleteData, eventID)
	containerPath := path[:strings.LastIndex(path, "/")+1]
	slog.Info("container's path in notify doc delete", "container path", containerPath)
	em.notify("delete", containerPath, path, deleteData, eventID)
}

// AddSubscriber adds a subscriber to the appropriate document or collection in the event manager's
// skiplist of subscribers. If adding was not successful, it returns false.
func (em *EventManager) AddSubscriber(path string, channel chan string, ctx context.Context, token string, coll containers.DocumentContainer, w http.ResponseWriter) bool {
	var subs []*Subscriber
	var exists bool
	if subs, exists = em.subscribers.Find(path); !exists {
		subs = make([]*Subscriber, 0)
	}
	subs = append(subs, &Subscriber{channel: channel, ctx: ctx, token: token})
	updated, err := em.subscribers.Upsert(path, func(key string, currValue []*Subscriber, exists bool) ([]*Subscriber, error) {
		return subs, nil
	})

	slog.Info("Subscribed client to", "path", path, "subscribers", subs)
	return updated && err == nil
}

// RemoveSubscriber removes a subscriber from the appropriate document or collection in the event manager's
// skiplist of subscribers. If it was unsuccessful, it returns false.
func (em *EventManager) RemoveSubscriber(path string, channel chan string, ctx context.Context, token string) bool {
	delsub := &Subscriber{channel: channel, ctx: ctx, token: token}
	if subs, exists := em.subscribers.Find(path); exists {
		var newSubs []*Subscriber
		for _, sub := range subs {
			if sub != delsub {
				newSubs = append(newSubs, sub)
			}
		}
		updated, err := em.subscribers.Upsert(path, func(key string, currValue []*Subscriber, exists bool) ([]*Subscriber, error) {
			return newSubs, nil
		})
		return updated && err == nil
	}
	return false
}

// ServeHTTP is the handler for all subscriptions and server-sent events. It adds the caller as
// a subscriber for the appropriate document or collection and starts the infinite loop to listen for
// notifications.
func (em *EventManager) ServeHTTP(w http.ResponseWriter, r *http.Request, path, token string, coll containers.DocumentContainer) {
	// Convert ResponseWriter to a writeFlusher
	wf, ok := w.(writeFlusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	slog.Info("Converted to writeFlusher")

	slog.Info("Header before sse", "headers", wf.Header())
	// Set up event stream connection
	wf.Header().Set("Content-Type", "text/event-stream")
	wf.Header().Set("Cache-Control", "no-cache")
	wf.Header().Set("Connection", "keep-alive")
	wf.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Last-Event-ID")
	wf.Header().Set("Access-Control-Allow-Origin", "*")
	slog.Info("Wrote to header", "headers", wf.Header())
	wf.Flush()

	slog.Info("Sent subscription headers")

	channel := make(chan string)
	firstChan := make(chan bool)
	ctx := r.Context()

	em.AddSubscriber(path, channel, ctx, token, coll, w)

	// if path == coll.GetFullPath() {
	// 	for _, doc := range coll.GetAllDocObjs(w) {
	// 		em.sendInitial(path, doc.GetFullPath(), doc.GetContent(), time.Now().UnixMilli(), wf)
	// 	}
	// } else {
	// 	docname := path[strings.LastIndex(path, "/")+1:]
	// 	slog.Info("doc name", "docname", docname)
	// 	em.sendInitial(path, path, coll.GetDocObject(docname).GetContent(), time.Now().UnixMilli(), wf)
	// }

	keepAliveTicker := time.NewTicker(15 * time.Second)
	defer keepAliveTicker.Stop()
	firstChan <- true
	// Loop forever
	for {
		select {
		case <-firstChan:
			close(firstChan)
			if path == coll.GetFullPath() {
				for _, doc := range coll.GetAllDocObjs(w) {
					em.sendInitial(path, doc.GetFullPath(), doc.GetContent(), time.Now().UnixMilli(), wf)
				}
			} else {
				docname := path[strings.LastIndex(path, "/")+1:]
				slog.Info("doc name", "docname", docname)
				em.sendInitial(path, path, coll.GetDocObject(docname).GetContent(), time.Now().UnixMilli(), wf)
			}
		case <-ctx.Done():
			// Client closed connection
			slog.Info("Client closed connection")
			return
		case <-keepAliveTicker.C:
			wf.Write([]byte(": keep-alive\n\n"))
			wf.Flush()
		case event := <-channel:
			slog.Info("Receiving on channel at", "token", token, "event", event)
			wf.Write([]byte(event))
			wf.Flush()
		}
	}
}

func (em *EventManager) sendInitial(subscriberpath, msgpath string, contents []byte, id int64, wf writeFlusher) {
	// Create data based on event type
	data := string(contents)

	// Build message with appropriate fields
	msg := fmt.Sprintf("event: update\ndata: %s\nid: %d\n\n", data, id)
	_, exist := em.subscribers.Find(subscriberpath)
	slog.Info("There are subscribers initially", "subscribers exist", exist, "subscriber path", subscriberpath)
	if subs, exists := em.subscribers.Find(subscriberpath); exists { // Update subscribers if there are any
		slog.Info("Sending", "msg", msg)
		for _, sub := range subs {
			sub.channel <- msg
			slog.Info("Sending on channel to", "token", sub.token)
			///event := <-sub.channel
			//wf.Write([]byte(event))
			//wf.Flush()

		}
		slog.Info("Finished sending notifications for", "message path", msgpath)
	} else {
		slog.Info("No data has been sent because there are currently no subscribers")
	}
	//return msg
	// event := <-sub.chan
	// wf.Write([]byte(msg))
	// wf.Flush()
}

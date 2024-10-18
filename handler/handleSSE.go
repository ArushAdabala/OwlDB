package handler

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

// Have an ID, make sure it is monotonically increasing, atomic int64
// Have a map from user tokens to a channel that takes a string
// Broadcast to all subscribers to that resource; get all subscribers, and send them all
// that message
// use neverending for loop for those who are subscribed, if something comes on the channel,
// send it to them, otherwise if they close the channel, break the loop
// need to handle deleting subscribers when they log out

type writeFlusher interface {
	http.ResponseWriter
	http.Flusher
}

type Subscriber struct {
	channel chan string
	token   string
	ctx     context.Context
}

// Maybe there is one of these for each structure, and they call notify
// How do I send each structure's data????? Without coupling?????
type EventManager struct {
	// The keys are the paths of the structure they're subscribed to, and the values are the tokens
	subscribers *skiplist.SkipList[string, []*Subscriber]
}

type EventManagerFactory struct{}

func NewEventManagerFactory() *EventManagerFactory {
	emf := &EventManagerFactory{}
	return emf
}

func (emf *EventManagerFactory) CreateEventManager() *EventManager {
	em := &EventManager{
		subscribers: skiplist.NewSkipList[string, []*Subscriber](16, 0.5),
	}
	return em
}

// effectively a broadcast this way
func (em *EventManager) Notify(eventName string, path string, contents interfaces.DocContent, id int64) {

	// Create event
	//var evt bytes.Buffer
	var data1 string
	if eventName == "update" {
		marshalled, err := json.Marshal(contents)
		if err != nil {
			slog.Error("errored while marshalling doc contents in notify")
			return
		}
		data1 = string(marshalled)
	} else if eventName == "delete" {
		data1 = fmt.Sprintf("\"%s\"", path)
	}

	//evt.WriteString(fmt.Sprintf("event: %s\ndata: %s\nid: %d\n\n", eventName, data1, id))
	msg := fmt.Sprintf("event: %s\ndata: %s\nid: %d\n\n", eventName, data1, id)
	_, exist := em.subscribers.Find(path)
	slog.Info("There are subscribers", "subscribers exist", exist, "path", path)
	if subs, exists := em.subscribers.Find(path); exists {
		slog.Info("Sending", "msg", msg)
		for _, sub := range subs {
			sub.channel <- msg
			slog.Info("Sending on channel to", "token", sub.token)
		}
		slog.Info("Finished sending notifications for", "path", path)
	} else {
		slog.Info("No data has been sent because there are currently no subscribers")
	}

	// // Send event
	// wf.Write(evt.Bytes())
	// wf.Flush()
}

func (em *EventManager) NotifyDocumentUpdate(path string, docData interfaces.DocContent) {
	// Broadcast the update event to all subscribers
	//em.broadcastEvent(path, "update", docData)
	eventID := time.Now().UnixMilli()
	em.Notify("update", path, docData, eventID)
	containerPath := path[:strings.LastIndex(path, "/")+1]
	slog.Info("container's path in notify doc update", "container path", containerPath)
	em.Notify("update", containerPath, docData, eventID)
}

func (em *EventManager) NotifyDocumentDelete(path string) {
	// Broadcast the delete event to all subscribers
	deleteData, _ := json.Marshal(path)
	//em.broadcastEvent(path, "delete", deleteData)
	eventID := time.Now().UnixMilli()
	em.Notify("delete", path, deleteData, eventID)
	containerPath := path[:strings.LastIndex(path, "/")+1]
	slog.Info("container's path in notify doc delete", "container path", containerPath)
	em.Notify("delete", containerPath, deleteData, eventID)
}

func (em *EventManager) AddSubscriber(path string, channel chan string, ctx context.Context, token string) bool {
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

func (em *EventManager) IsSubscribed(path string) bool {
	_, exists := em.subscribers.Find(path)
	return exists
}

// collection subscription
// func (collhandler *CollectionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request, path, token string) {
// 	// Convert ResponseWriter to a writeFlusher
// 	// type writeFlusher interface {
// 	// 	http.ResponseWriter
// 	// 	http.Flusher
// 	// }

// 	wf, ok := w.(writeFlusher)
// 	if !ok {
// 		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
// 		return
// 	}

// 	slog.Info("Converted to writeFlusher")

// 	slog.Info("Header before sse", "headers", wf.Header())
// 	// Set up event stream connection
// 	wf.Header().Set("Content-Type", "text/event-stream")
// 	wf.Header().Set("Cache-Control", "no-cache")
// 	wf.Header().Set("Connection", "keep-alive")
// 	wf.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Last-Event-ID")
// 	wf.Header().Set("Access-Control-Allow-Origin", "*")
// 	//wf.WriteHeader(http.StatusOK)
// 	slog.Info("Wrote to header", "headers", wf.Header())
// 	wf.Flush()

// 	slog.Info("Sent subscription headers")

// 	channel := make(chan string)
// 	ctx := r.Context()

// 	collhandler.eventmanager.AddSubscriber(path, channel, ctx, token)
// 	slog.Info("collection's path when being subscribed to is", "path", path)
// 	for _, doc := range collhandler.coll.GetAllDocObjs(w) {
// 		collhandler.eventmanager.AddSubscriber(doc.GetReturnPath(), channel, ctx, token)
// 		defer collhandler.eventmanager.RemoveSubscriber(doc.GetReturnPath(), channel, r.Context(), token)
// 	}

// 	keepAliveTicker := time.NewTicker(15 * time.Second)
// 	defer keepAliveTicker.Stop()

// 	// Loop forever
// 	for {
// 		select {
// 		case <-ctx.Done():
// 			// Client closed connection
// 			slog.Info("Client closed connection")
// 			return
// 		case <-keepAliveTicker.C:
// 			wf.Write([]byte(": keep-alive\n\n"))
// 			wf.Flush()
// 		case event := <-channel:
// 			slog.Info("Receiving on channel at", "token", token)
// 			wf.Write([]byte(event))
// 			wf.Flush()
// 		}
// 	}
// }

// document subscription
func (em *EventManager) ServeHTTP(w http.ResponseWriter, r *http.Request, path, token string) {
	// Convert ResponseWriter to a writeFlusher
	// type writeFlusher interface {
	// 	http.ResponseWriter
	// 	http.Flusher
	// }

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
	//wf.WriteHeader(http.StatusOK)
	slog.Info("Wrote to header", "headers", wf.Header())
	wf.Flush()

	slog.Info("Sent subscription headers")

	channel := make(chan string)
	ctx := r.Context()

	// if strings.HasSuffix(path, "/") { // collection
	// 	em.AddSubscriber(path, channel, ctx, token)
	// 	slog.Info("collection's path when being subscribed to is", "path", path)
	// 	for _, doc := range collhandler.coll.GetAllDocObjs(w) {
	// 		em.AddSubscriber(doc.GetReturnPath(), channel, ctx, token)
	// 		defer em.RemoveSubscriber(doc.GetReturnPath(), channel, r.Context(), token)
	// 	}
	// } else {
	// 	em.AddSubscriber(path, channel, ctx, token)
	// 	defer em.RemoveSubscriber(path, channel, r.Context(), token)
	// }
	em.AddSubscriber(path, channel, ctx, token)

	keepAliveTicker := time.NewTicker(15 * time.Second)
	defer keepAliveTicker.Stop()

	// Loop forever
	for {
		select {
		case <-ctx.Done():
			// Client closed connection
			slog.Info("Client closed connection")
			return
		case <-keepAliveTicker.C:
			wf.Write([]byte(": keep-alive\n\n"))
			wf.Flush()
		case event := <-channel:
			slog.Info("Receiving on channel at", "token", token)
			wf.Write([]byte(event))
			wf.Flush()
		}
	}
}

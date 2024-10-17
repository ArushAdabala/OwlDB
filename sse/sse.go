package sse

import (
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/sseinterface"
)

// Have an ID, make sure it is monotonically increasing, atomic int64
// Have a map from user tokens to a channel that takes a string
// Broadcast to all subscribers to that resource; get all subscribers, and send them all
// that message
// use neverending for loop for those who are subscribed, if something comes on the channel,
// send it to them, otherwise if they close the channel, break the loop
// need to handle deleting subscribers when they log out

// type counter struct{}

type writeFlusher interface {
	http.ResponseWriter
	http.Flusher
}

type Subscriber struct {
	channel chan string
	token   string
	ctx     context.Context
}

type subscriberFactory struct{}

// Maybe there is one of these for each structure, and they call notify
// How do I send each structure's data????? Without coupling?????
type EventManager struct {
	// The keys are the paths of the structure they're subscribed to, and the values are the tokens
	subscribers map[string][]*Subscriber
	// The keys are the channels of the doc/coll and the values are the tokens
	channels map[chan string]string
}

type EventManagerFactory struct{}

func NewEventManagerFactory() *EventManagerFactory {
	emf := &EventManagerFactory{}
	return emf
}

func (emf *EventManagerFactory) CreateEventManager() *EventManager {
	em := &EventManager{
		subscribers: make(map[string][]*Subscriber),
		channels:    make(map[chan string]string),
	}
	return em
}

func NewFactory() *subscriberFactory {
	subf := &subscriberFactory{}
	return subf
}

func (subf *subscriberFactory) CreateSubscriber(channel chan string, writer writeFlusher) sseinterface.Subscriber {
	sub := &Subscriber{
		channel: channel,
	}
	return sub
}

// func (em *EventManager) Subscribe(name string, usertoken string) {
// 	em.subscribers[name] = append(em.subscribers[name], usertoken)
// }

// effectively a broadcast this way
func (em *EventManager) Notify(eventName string, path string, contents []byte, id int64) {

	// Create event
	//var evt bytes.Buffer
	var data1 string
	if eventName == "update" {
		data1 = string(contents)
	} else if eventName == "delete" {
		data1 = fmt.Sprintf("\"%s\"", path)
	}

	//evt.WriteString(fmt.Sprintf("event: %s\ndata: %s\nid: %d\n\n", eventName, data1, id))
	msg := fmt.Sprintf("event: %s\ndata: %s\nid: %d\n\n", eventName, data1, id)
	if subs, exists := em.subscribers[path]; exists {
		for _, sub := range subs {
			sub.channel <- msg
		}
	}

	slog.Info("Sending", "msg", msg)

	// // Send event
	// wf.Write(evt.Bytes())
	// wf.Flush()
}

// func (em *EventManager) broadcastEvent(name string, eventName string, eventData []byte) {
// 	// TO-DO: Need to lock access
// 	if subscribers, exists := em.subscribers[name]; exists {
// 		eventID := time.Now().UnixMilli()
// 		for _, sub := range subscribers {
// 			sub.Notify(sub.wf, eventName, name, eventData, eventID)
// 		}
// 	}
// }

func (em *EventManager) AddSubscriber(path string, channel chan string, ctx context.Context, token string) {
	// TO-DO: Need to lock access
	// wf, ok := w.(writeFlusher)
	// if !ok {
	// 	http.Error(w, "streaming unsupported", http.StatusInternalServerError)
	// 	return
	// }

	em.subscribers[path] = append(em.subscribers[path], &Subscriber{channel: channel, ctx: ctx, token: token})
	slog.Info("Subscribed client to", "path", path)

	// ticker := time.NewTicker(15 * time.Second)
	// defer ticker.Stop()

	// for {
	// 	select {
	// 	case <-r.Context().Done():
	// 		// Client closed the connection
	// 		slog.Info("Client closed connection")
	// 		return
	// 	case <-ticker.C:
	// 		// Send a comment to keep the connection alive
	// 		wf.Write([]byte(": keep-alive\n\n"))
	// 		wf.Flush()
	// 	}
	// }
}

func (em *EventManager) RemoveSubscriber(path string, channel chan string, ctx context.Context, token string) {
	delsub := &Subscriber{channel: channel, ctx: ctx, token: token}
	if subs, exists := em.subscribers[path]; exists {
		var newSubs []*Subscriber
		for _, sub := range subs {
			if sub != delsub {
				newSubs = append(newSubs, sub)
			}
		}
		em.subscribers[path] = newSubs
	}
}

// func New() counter {
// 	return counter{}
// }

func (em *EventManager) NotifyDocumentUpdate(path string, docData []byte) {
	// Broadcast the update event to all subscribers
	//em.broadcastEvent(path, "update", docData)
	eventID := time.Now().UnixMilli()
	em.Notify("update", path, docData, eventID)
}

func (em *EventManager) NotifyDocumentDelete(path string) {
	// Broadcast the delete event to all subscribers
	deleteData, _ := json.Marshal(path)
	//em.broadcastEvent(path, "delete", deleteData)
	eventID := time.Now().UnixMilli()
	em.Notify("delete", path, deleteData, eventID)
}

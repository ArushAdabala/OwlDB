package sse

import (
	"bytes"
	"fmt"
	"log/slog"
	"net/http"
	"strconv"
	"time"
)

// Have an ID, make sure it is monotonically increasing, atomic int64
// Have a map from user tokens to a channel that takes a string
// Broadcast to all subscribers to that resource; get all subscribers, and send them all
// that message
// use neverending for loop for those who are subscribed, if something comes on the channel,
// send it to them, otherwise if they close the channel, break the loop
// need to handle deleting subscribers when they log out

type counter struct{}

type writeFlusher interface {
	http.ResponseWriter
	http.Flusher
}

type Subscriber struct {
	channel chan string
	wf      writeFlusher
}

// Maybe there is one of these for each structure, and they call notify
// How do I send each structure's data????? Without coupling?????
type EventManager struct {
	// The keys are the paths of the structure they're subscribed to, and the values are the tokens
	subscribers map[string][]string
	// The keys are the channels of the doc/coll and the values are the tokens
	channels map[chan string]string
}

func (em *EventManager) Subscribe(name string, usertoken string) {
	em.subscribers[name] = append(em.subscribers[name], usertoken)
}

func (em *EventManager) Notify(wf writeFlusher, ctr int, eventName string, path string) {
	// Create event
	var evt bytes.Buffer
	var data1 string
	timeSince := time.Now().UnixMilli()
	if eventName == "update" {
		data1 = string()
	} else if eventName == "delete" {
		data1 = fmt.Sprintf("\"%s\"", path)
	}

	evt.WriteString(fmt.Sprintf("event: %s\ndata: %s\nid: %d\n\n", eventName, data1, timeSince))

	slog.Info("Sending", "msg", evt.String())

	// Send event
	wf.Write(evt.Bytes())
	wf.Flush()
}

func New() counter {
	return counter{}
}

func (em *EventManager) ServeHTTP(w http.ResponseWriter, r *http.Request) {
	// Check Last-Event-ID
	lastEventID := r.Header.Get("Last-Event-ID")
	slog.Info("ServeHTTP", "Last-Event-ID", lastEventID)

	// Convert ResponseWriter to a writeFlusher
	wf, ok := w.(writeFlusher)
	if !ok {
		http.Error(w, "streaming unsupported", http.StatusInternalServerError)
		return
	}

	slog.Info("Converted to writeFlusher")

	// Set up event stream connection
	wf.Header().Set("Content-Type", "text/event-stream")
	wf.Header().Set("Cache-Control", "no-cache")
	wf.Header().Set("Connection", "keep-alive")
	wf.Header().Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Last-Event-ID")
	wf.Header().Set("Access-Control-Allow-Origin", "*")
	wf.WriteHeader(http.StatusOK)
	wf.Flush()

	slog.Info("Sent headers")

	ctr := 0

	if lastEventID != "" {
		val, err := strconv.Atoi(lastEventID)
		if err != nil {
			slog.Error("invalid last event id", "Last-Event-ID", lastEventID)
		} else {
			ctr = val
		}
	}

	// Send intial message
	em.Notify(wf, ctr)
	ctr++

	// Loop forever
	for {
		select {
		case <-r.Context().Done():
			// Client closed connection
			slog.Info("Client closed connection")
			return
		case <-time.After(15 * time.Second):
			// Send comment line to keep connection alive
			em.Notify(wf, ctr)
			ctr++
		// below case should check if anything has come on any channels
		case <-time.After(1 * time.Second):
			em.Notify(wf, ctr)
			ctr++
		}
	}
}

func (em *EventManager) Broadcast() {

}

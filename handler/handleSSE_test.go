package handler

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"net/http"
	"net/http/httptest"
	"strings"
	"sync"
	"testing"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

func TestHandleSSE_DocumentSubscription(t *testing.T) {
	// Initialize the EventManager
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	// Create a DocumentContainer and add a document
	collPath := "/testCollection/"
	docName := "testDoc"
	docPath := collPath + docName
	coll := containers.NewDocumentContainer(collPath)
	docData := containers.NewDocContent()
	docData["field"] = "initial value"
	coll.UpsertDoc(docName, docData)

	// Set up the SSE handler
	handler := func(w http.ResponseWriter, r *http.Request) {
		token := "testToken"
		path := r.URL.Path
		em.ServeHTTP(w, r, path, token, coll)
	}

	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Simulate a subscriber to the document
	events := make(chan string, 10)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, err := http.NewRequest("GET", server.URL+docPath, nil)
		if err != nil {
			t.Fatalf("Error creating request: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Error making request: %v", err)
		}
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)
		for {
			select {
			case <-time.After(2 * time.Second):
				return
			default:
				line, err := reader.ReadString('\n')
				if err != nil {
					if err == io.EOF {
						return
					}
					t.Fatalf("Error reading response: %v", err)
				}
				if strings.HasPrefix(line, "data: ") {
					events <- strings.TrimPrefix(strings.TrimSpace(line), "data: ")
				}
			}
		}
	}()

	// Wait for the initial event
	select {
	case event := <-events:
		var receivedData containers.DocContent
		if err := json.Unmarshal([]byte(event), &receivedData); err != nil {
			t.Errorf("Error unmarshaling event data: %v", err)
		}
		if receivedData["field"] != "initial value" {
			t.Errorf("Expected field 'initial value', got '%v'", receivedData["field"])
		}
	case <-time.After(1 * time.Second):
		t.Errorf("Did not receive initial event")
	}

	// Update the document
	updatedData := containers.NewDocContent()
	updatedData["field"] = "updated value"
	coll.UpsertDoc(docName, updatedData)
	em.NotifyDocumentUpdate(docPath, updatedData)

	// Wait for the update event
	select {
	case event := <-events:
		var receivedData containers.DocContent
		if err := json.Unmarshal([]byte(event), &receivedData); err != nil {
			t.Errorf("Error unmarshaling update event data: %v", err)
		}
		if receivedData["field"] != "updated value" {
			t.Errorf("Expected field 'updated value', got '%v'", receivedData["field"])
		}
	case <-time.After(1 * time.Second):
		t.Errorf("Did not receive update event")
	}

	// Delete the document
	coll.DeleteDoc(docName)
	em.NotifyDocumentDelete(docPath)

	// Wait for the delete event
	select {
	case event := <-events:
		var deletedPath string
		if err := json.Unmarshal([]byte(event), &deletedPath); err != nil {
			t.Errorf("Error unmarshaling delete event data: %v", err)
		}
		if deletedPath != docPath {
			t.Errorf("Expected deleted path '%s', got '%s'", docPath, deletedPath)
		}
	case <-time.After(1 * time.Second):
		t.Errorf("Did not receive delete event")
	}

	// Clean up
	wg.Wait()
}

func TestHandleSSE_CollectionSubscription(t *testing.T) {
	// Initialize the EventManager
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	// Create a DocumentContainer
	collPath := "/testCollection/"
	coll := containers.NewDocumentContainer(collPath)

	// Set up the SSE handler
	handler := func(w http.ResponseWriter, r *http.Request) {
		token := "testToken"
		path := r.URL.Path
		em.ServeHTTP(w, r, path, token, coll)
	}

	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Simulate a subscriber to the collection
	events := make(chan string, 10)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, err := http.NewRequest("GET", server.URL+collPath, nil)
		if err != nil {
			t.Fatalf("Error creating request: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Error making request: %v", err)
		}
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)
		for {
			select {
			case <-time.After(2 * time.Second):
				return
			default:
				line, err := reader.ReadString('\n')
				if err != nil {
					if err == io.EOF {
						return
					}
					t.Fatalf("Error reading response: %v", err)
				}
				if strings.HasPrefix(line, "data: ") {
					events <- strings.TrimPrefix(strings.TrimSpace(line), "data: ")
				}
			}
		}
	}()

	// Wait for initial events (should be none since collection is empty)
	select {
	case event := <-events:
		t.Errorf("Received unexpected initial event: %s", event)
	case <-time.After(500 * time.Millisecond):
		// No initial events, as expected
	}

	// Add a new document to the collection
	docName := "newDoc"
	docPath := collPath + docName
	docData := containers.NewDocContent()
	docData["field"] = "value"
	coll.UpsertDoc(docName, docData)
	em.NotifyDocumentUpdate(docPath, docData)

	// Wait for the update event
	select {
	case event := <-events:
		var receivedData containers.DocContent
		if err := json.Unmarshal([]byte(event), &receivedData); err != nil {
			t.Errorf("Error unmarshaling event data: %v", err)
		}
		if receivedData["field"] != "value" {
			t.Errorf("Expected field 'value', got '%v'", receivedData["field"])
		}
	case <-time.After(1 * time.Second):
		t.Errorf("Did not receive event for new document")
	}

	// Clean up
	wg.Wait()
}

func TestHandleSSE_MultipleSubscribers(t *testing.T) {
	// Initialize the EventManager
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	// Create a DocumentContainer and add a document
	collPath := "/testCollection/"
	docName := "testDoc"
	docPath := collPath + docName
	coll := containers.NewDocumentContainer(collPath)
	docData := containers.NewDocContent()
	docData["field"] = "initial value"
	coll.UpsertDoc(docName, docData)

	// Set up the SSE handler
	handler := func(w http.ResponseWriter, r *http.Request) {
		token := "testToken"
		path := r.URL.Path
		em.ServeHTTP(w, r, path, token, coll)
	}

	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Simulate multiple subscribers to the document
	numSubscribers := 5
	eventsList := make([]chan string, numSubscribers)
	var wg sync.WaitGroup

	for i := 0; i < numSubscribers; i++ {
		events := make(chan string, 10)
		eventsList[i] = events
		wg.Add(1)
		go func(idx int) {
			defer wg.Done()
			req, err := http.NewRequest("GET", server.URL+docPath, nil)
			if err != nil {
				t.Fatalf("Error creating request: %v", err)
			}
			resp, err := http.DefaultClient.Do(req)
			if err != nil {
				t.Fatalf("Error making request: %v", err)
			}
			defer resp.Body.Close()

			reader := bufio.NewReader(resp.Body)
			for {
				select {
				case <-time.After(2 * time.Second):
					return
				default:
					line, err := reader.ReadString('\n')
					if err != nil {
						if err == io.EOF {
							return
						}
						t.Fatalf("Subscriber %d: Error reading response: %v", idx, err)
					}
					if strings.HasPrefix(line, "data: ") {
						events <- strings.TrimPrefix(strings.TrimSpace(line), "data: ")
					}
				}
			}
		}(i)
	}

	// Wait for the initial events
	for i, events := range eventsList {
		select {
		case event := <-events:
			var receivedData containers.DocContent
			if err := json.Unmarshal([]byte(event), &receivedData); err != nil {
				t.Errorf("Subscriber %d: Error unmarshaling event data: %v", i, err)
			}
			if receivedData["field"] != "initial value" {
				t.Errorf("Subscriber %d: Expected field 'initial value', got '%v'", i, receivedData["field"])
			}
		case <-time.After(1 * time.Second):
			t.Errorf("Subscriber %d: Did not receive initial event", i)
		}
	}

	// Update the document
	updatedData := containers.NewDocContent()
	updatedData["field"] = "updated value"
	coll.UpsertDoc(docName, updatedData)
	em.NotifyDocumentUpdate(docPath, updatedData)

	// Wait for the update events
	for i, events := range eventsList {
		select {
		case event := <-events:
			var receivedData containers.DocContent
			if err := json.Unmarshal([]byte(event), &receivedData); err != nil {
				t.Errorf("Subscriber %d: Error unmarshaling update event data: %v", i, err)
			}
			if receivedData["field"] != "updated value" {
				t.Errorf("Subscriber %d: Expected field 'updated value', got '%v'", i, receivedData["field"])
			}
		case <-time.After(1 * time.Second):
			t.Errorf("Subscriber %d: Did not receive update event", i)
		}
	}

	// Clean up
	wg.Wait()
}

func TestHandleSSE_NonExistentPath(t *testing.T) {
	// Initialize the EventManager
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	// Create a DocumentContainer without any documents
	collPath := "/testCollection/"
	nonExistentDocName := "nonExistentDoc"
	nonExistentDocPath := collPath + nonExistentDocName
	coll := containers.NewDocumentContainer(collPath)

	// Set up the SSE handler
	handler := func(w http.ResponseWriter, r *http.Request) {
		token := "testToken"
		path := r.URL.Path
		em.ServeHTTP(w, r, path, token, coll)
	}

	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Simulate a subscriber to the non-existent document
	events := make(chan string, 10)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, err := http.NewRequest("GET", server.URL+nonExistentDocPath, nil)
		if err != nil {
			t.Fatalf("Error creating request: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Error making request: %v", err)
		}
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)
		for {
			select {
			case <-time.After(2 * time.Second):
				return
			default:
				line, err := reader.ReadString('\n')
				if err != nil {
					if err == io.EOF {
						return
					}
					t.Fatalf("Error reading response: %v", err)
				}
				if strings.HasPrefix(line, "data: ") {
					events <- strings.TrimPrefix(strings.TrimSpace(line), "data: ")
				}
			}
		}
	}()

	// Wait to ensure no initial event is received
	select {
	case event := <-events:
		t.Errorf("Received unexpected event for non-existent document: %s", event)
	case <-time.After(500 * time.Millisecond):
		// No event received, as expected
	}

	// Now create the document and notify
	docData := containers.NewDocContent()
	docData["field"] = "new value"
	coll.UpsertDoc(nonExistentDocName, docData)
	em.NotifyDocumentUpdate(nonExistentDocPath, docData)

	// Wait for the update event
	select {
	case event := <-events:
		var receivedData containers.DocContent
		if err := json.Unmarshal([]byte(event), &receivedData); err != nil {
			t.Errorf("Error unmarshaling event data: %v", err)
		}
		if receivedData["field"] != "new value" {
			t.Errorf("Expected field 'new value', got '%v'", receivedData["field"])
		}
	case <-time.After(1 * time.Second):
		t.Errorf("Did not receive event after creating the document")
	}

	// Clean up
	wg.Wait()
}

func TestHandleSSE_ClientDisconnect(t *testing.T) {
	// Initialize the EventManager
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	// Create a DocumentContainer and add a document
	collPath := "/testCollection/"
	docName := "testDoc"
	docPath := collPath + docName
	coll := containers.NewDocumentContainer(collPath)
	docData := containers.NewDocContent()
	docData["field"] = "initial value"
	coll.UpsertDoc(docName, docData)

	// Set up the SSE handler
	handler := func(w http.ResponseWriter, r *http.Request) {
		token := "testToken"
		path := r.URL.Path
		em.ServeHTTP(w, r, path, token, coll)
	}

	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Simulate a subscriber to the document who disconnects
	events := make(chan string, 10)
	var wg sync.WaitGroup
	wg.Add(1)
	ctx, cancel := context.WithCancel(context.Background())
	go func() {
		defer wg.Done()
		req, err := http.NewRequestWithContext(ctx, "GET", server.URL+docPath, nil)
		if err != nil {
			t.Fatalf("Error creating request: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			if ctx.Err() != nil {
				// Expected error due to context cancellation
				return
			}
			t.Fatalf("Error making request: %v", err)
		}
		defer resp.Body.Close()

		reader := bufio.NewReader(resp.Body)
		for {
			line, err := reader.ReadString('\n')
			if err != nil {
				if err == io.EOF {
					return
				}
				t.Fatalf("Error reading response: %v", err)
			}
			if strings.HasPrefix(line, "data: ") {
				events <- strings.TrimPrefix(strings.TrimSpace(line), "data: ")
			}
		}
	}()

	// Wait for the initial event
	select {
	case event := <-events:
		var receivedData containers.DocContent
		if err := json.Unmarshal([]byte(event), &receivedData); err != nil {
			t.Errorf("Error unmarshaling event data: %v", err)
		}
		if receivedData["field"] != "initial value" {
			t.Errorf("Expected field 'initial value', got '%v'", receivedData["field"])
		}
	case <-time.After(1 * time.Second):
		t.Errorf("Did not receive initial event")
	}

	// Simulate client disconnect
	cancel()

	// Wait to ensure the client has disconnected
	time.Sleep(500 * time.Millisecond)

	// Update the document
	updatedData := containers.NewDocContent()
	updatedData["field"] = "updated value"
	coll.UpsertDoc(docName, updatedData)
	em.NotifyDocumentUpdate(docPath, updatedData)

	// Ensure no event is received after disconnect
	select {
	case event := <-events:
		t.Errorf("Received event after client disconnected: %s", event)
	case <-time.After(500 * time.Millisecond):
		// No event received, as expected
	}

	// Clean up
	wg.Wait()
}

func TestHandleSSE_NoSubscribers(t *testing.T) {
	// Initialize the EventManager without any subscribers
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	// Create a DocumentContainer and add a document
	collPath := "/testCollection/"
	docName := "testDoc"
	docPath := collPath + docName
	coll := containers.NewDocumentContainer(collPath)
	docData := containers.NewDocContent()
	docData["field"] = "initial value"
	coll.UpsertDoc(docName, docData)

	// Ensure no subscribers exist
	subscribers, exists := em.Subscribers.Find(docPath)
	if exists && len(subscribers) > 0 {
		t.Fatalf("Expected no subscribers, found %d", len(subscribers))
	}

	// Notify an update
	em.NotifyDocumentUpdate(docPath, docData)

	// Since there are no subscribers, nothing should happen (no errors)
}

func TestHandleSSE_InvalidPath(t *testing.T) {
	// Initialize the EventManager
	emFactory := NewEventManagerFactory()
	em := emFactory.CreateEventManager(skiplist.NewFactory[string, []*Subscriber]())

	// Create an empty DocumentContainer
	coll := containers.NewDocumentContainer("/testCollection/")

	// Set up the SSE handler
	handler := func(w http.ResponseWriter, r *http.Request) {
		token := "testToken"
		path := r.URL.Path
		em.ServeHTTP(w, r, path, token, coll)
	}

	// Create a test server
	server := httptest.NewServer(http.HandlerFunc(handler))
	defer server.Close()

	// Simulate a subscriber to an invalid path
	invalidPath := "/invalidPath"
	events := make(chan string, 10)
	var wg sync.WaitGroup
	wg.Add(1)
	go func() {
		defer wg.Done()
		req, err := http.NewRequest("GET", server.URL+invalidPath, nil)
		if err != nil {
			t.Fatalf("Error creating request: %v", err)
		}
		resp, err := http.DefaultClient.Do(req)
		if err != nil {
			t.Fatalf("Error making request: %v", err)
		}
		defer resp.Body.Close()

		// Expecting an error or empty response
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			t.Fatalf("Error reading response: %v", err)
		}
		if len(body) > 0 {
			t.Errorf("Expected empty body for invalid path, got: %s", string(body))
		}
	}()

	// Clean up
	wg.Wait()
}

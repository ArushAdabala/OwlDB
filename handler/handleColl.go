// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth.
package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/collection"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/sseinterface"
)

// A CollectionHandler is a container of the current collection being operated on, the document
// containing the current collection, and a document factory for creating a new document as needed.
// CollectionHandler should only be instantiated inside of HandleDoc, and then HandleColl will
// operate on the CollectionHandler.
type CollectionHandler struct {
	doc          interfaces.Document
	coll         interfaces.DocumentContainer
	body         []byte
	docFactory   interfaces.DocumentFactory
	eventmanager sseinterface.EventManager
}

// NewCollectionHandler creates a pointer to a new CollectionHandler with all of its fields initialized
// and returns that CollectionHandler to the caller. None of the parameters passed should be nil.
func NewCollectionHandler(doc interfaces.Document, coll interfaces.DocumentContainer, docFact interfaces.DocumentFactory, body []byte, em sseinterface.EventManager) *CollectionHandler {
	return &CollectionHandler{doc: doc, coll: coll, docFactory: docFact, body: body, eventmanager: em}
}

// HandleColl is a handler function which handles requests on collections, or passes on responsibility
// to the document that follows the collection in the path. The url path should be of the structure
// /{collname}/... where the collection is the first item in the path after a leading slash.
func (collhandler CollectionHandler) HandleColl(w http.ResponseWriter, r *http.Request) {

	// Variables for writing the request response
	var status int
	var jsonMessage []byte
	var err error

	slog.Info("Handling collection now")

	// Getting the collection name from the path
	splitPath := strings.Split(r.URL.Path, "/")
	collname := splitPath[1]

	// Check if the collection is not the stopping place of the request, and pass on responsibilities
	if len(splitPath) >= 3 && splitPath[2] != "" { // A document follows the collection in the path
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+collname) // URL paths should start with slash
		docname := splitPath[2]
		doc := collhandler.coll.GetDocObject(docname)
		slog.Info("Checking if document is nil", "docname", docname, "doc is nil", doc == nil)
		if doc == nil { // This is either an error stopping place, or the document is being created
			if len(splitPath) > 3 && splitPath[3] != "" && r.Method == http.MethodGet { // wants to do something with future colls/docs
				http.Error(w, fmt.Sprintf(`"unable to retrieve document %s: not found"`, docname), http.StatusNotFound) // TO-DO: still technically incorrect, i fear that errors are recursive as well
				return
			} else if len(splitPath) > 3 && splitPath[3] != "" && splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut { // trying to create a collection on nonexistent document
				http.Error(w, fmt.Sprintf(`"unable to create collection: unable to retrieve document %s: not found"`, docname), http.StatusNotFound)
				return
			} else if len(splitPath) == 3 {
				// Handle creating a new document.
				// Read the request body.
				body := collhandler.body
				slog.Info("This is the document body in handlecoll", "docbody", body, "body length", len(body))

				if body == nil {
					http.Error(w, `"content type must be application/json"`, http.StatusBadRequest)
					return
				}

				if len(body) == 0 {
					http.Error(w, `"body is invalid JSON: unexpected end of JSON input"`, http.StatusBadRequest)
					return
				}
				// This sets the path which is returned on GET requests containing this document
				strippedBody := bytes.Trim(body, "'")
				fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
				fullPath = strings.TrimPrefix(fullPath, "/v1/")
				returnPath := fullPath[strings.Index(fullPath, "/"):]
				doc = collhandler.docFactory.CreateDocument(strippedBody, returnPath)
				slog.Info("Creating a nonexistent document", "docname", docname, "doc body", strippedBody)
			}
		}
		dochandler := NewDocumentHandler(collhandler.coll, doc, collection.NewFactory(), collhandler.body, collhandler.eventmanager)
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+collname)
		slog.Info("Sending to handle document", "docname", docname, "doc is not nil", doc != nil)

		// for checking subscribers upon new document addition
		fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
		fullPath = strings.TrimPrefix(fullPath, "/v1/")
		collPath := fullPath[:strings.Index(fullPath, fmt.Sprintf("%s/", collname))+len(collname)+1]
		slog.Info("this is collpath", "coll path", collPath)
		if collhandler.eventmanager.IsSubscribed(collPath) {
			channel := make(chan string)
			token := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
			collhandler.eventmanager.AddSubscriber(doc.GetReturnPath(), channel, r.Context(), token)
		}
		dochandler.HandleDoc(w, r)
		return
	}

	slog.Info("Collection is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Headers have been set in collection put")
		if collhandler.doc.GetCollection(collname) != nil {
			http.Error(w, fmt.Sprintf(`"unable to create collection %s: exists"`, collname), http.StatusBadRequest)
			return
		} else {
			coll := collhandler.coll
			collhandler.doc.AddCollection(collname, coll)

			jsonMessage, err = json.Marshal(map[string]string{"uri": r.Context().Value(ContextFullPath("fullPath")).(string)})
			if err != nil {
				slog.Error("Errored while marshalling collection's path in a PUT request", "error", err.Error())
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			status = http.StatusCreated
		}
	case http.MethodGet:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		slog.Info("Headers have been set in collection get")
		var coll interfaces.DocumentContainer
		coll = collhandler.coll
		if coll == nil {
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
		} else {
			jsonMessage, err = json.Marshal(coll.GetAllDocuments(w)) //Get all documents from the database.
			if err != nil {
				slog.Error("Errored while marshalling all document's on a collection GET request", "error", err.Error())
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
			mode := r.URL.Query().Get("mode")
			if mode == "subscribe" {
				fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
				fullPath = strings.TrimPrefix(fullPath, "/v1/")
				collPath := fullPath[:strings.Index(fullPath, fmt.Sprintf("%s/", collname))+len(collname)+1]
				providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				collhandler.ServeHTTP(w, r, collPath, providedtoken)
			} else {
				w.Header().Set("Content-Type", "application/json")
			}

			status = http.StatusOK
		}
	case http.MethodPost:
	case http.MethodDelete:
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Send a Created status response and the JSON data response.
	w.WriteHeader(status)
	w.Write(jsonMessage)
}

func (collhandler *CollectionHandler) ServeHTTP(w http.ResponseWriter, r *http.Request, path, token string) {
	// Convert ResponseWriter to a writeFlusher
	type writeFlusher interface {
		http.ResponseWriter
		http.Flusher
	}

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

	collhandler.eventmanager.AddSubscriber(path, channel, ctx, token)
	slog.Info("collection's path when being subscribed to is", "path", path)
	for _, doc := range collhandler.coll.GetAllDocObjs(w) {
		collhandler.eventmanager.AddSubscriber(doc.GetReturnPath(), channel, ctx, token)
		defer collhandler.eventmanager.RemoveSubscriber(doc.GetReturnPath(), channel, r.Context(), token)
	}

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

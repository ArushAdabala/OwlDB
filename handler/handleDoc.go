// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth.
package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"time"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/sseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/validator"
)

// A DocumentHandler is a container of the current document being operated on, the structure
// containing it, and a collection factory for creating a new collection as needed.
// DocumentHandler should only be instantiated inside of HandleColl or HandleDB, and then HandleDoc will
// operate on the DocumentHandler.
type DocumentHandler struct {
	container    interfaces.DocumentContainer
	doc          interfaces.Document
	collFactory  interfaces.CollectionFactory
	body         []byte
	eventManager sseinterface.EventManager
}

// NewDocumentHandler creates a pointer to a new DocumentHandler with all of its fields initialized
// and returns that DocumentHandler to the caller. None of the parameters passed should be nil.
func NewDocumentHandler(container interfaces.DocumentContainer, doc interfaces.Document, collFact interfaces.CollectionFactory, body []byte, em sseinterface.EventManager) *DocumentHandler {
	return &DocumentHandler{container: container, doc: doc, collFactory: collFact, body: body, eventManager: em}
}

// HandleDoc is a handler function which handles requests on documents, or passes on responsibility
// to the collection that follows the document in the path. The url path should be of the structure
// /{docname}/... where the document is the first item in the path after a leading slash.
func (dochandler *DocumentHandler) HandleDoc(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling document now")
	splitPath := strings.Split(r.URL.Path, "/")
	docname := splitPath[1]
	if len(splitPath) > 3 && splitPath[2] != "" { // collection following document in path
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+docname) // should start with slash
		collname := splitPath[2]
		coll := dochandler.doc.GetCollection(collname)
		if coll == nil {
			if len(splitPath) >= 4 && r.Method == http.MethodGet { // get request on a collection or document
				http.Error(w, fmt.Sprintf(`"unable to retrieve collection %s: not found"`, collname), http.StatusNotFound)
				return
			} else if len(splitPath) >= 4 && splitPath[len(splitPath)-1] != "" && r.Method == http.MethodPut {
				http.Error(w, `"containing collection/document does not exist"`, http.StatusNotFound)
				return
			} else if len(splitPath) > 4 && splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut {
				http.Error(w, fmt.Sprintf(`"unable to create collection: unable to retrieve collection %s: not found"`, collname), http.StatusNotFound)
				return
			} else if len(splitPath) == 4 && splitPath[3] == "" {
				coll = dochandler.collFactory.CreateCollection()
				slog.Info("Creating a nonexistent collection", "collname", collname, "coll is still nil", coll == nil)
			}
		}
		collhandler := NewCollectionHandler(dochandler.doc, coll, document.NewFactory(), dochandler.body, dochandler.eventManager)
		slog.Info("Sending to handle collection", "collname", collname, "coll is not nil", coll != nil)
		collhandler.HandleColl(w, r) // document will only be followed by collection
		return
	}

	slog.Info("Document is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Headers have been set in document put")
		// Handle creating a new document.
		// Get the database, create a new document, and add the document to the database.
		container := dochandler.container
		if container == nil {
			http.Error(w, `"containing collection/document does not exist"`, http.StatusNotFound)
			return
		} else {
			existed := false
			if container.GetDocument(w, docname) != nil {
				existed = true
			}
			doc := dochandler.doc
			ok := container.AddDocument(docname, doc)
			if !ok {
				slog.Error("Did not properly add document", "docname", docname, "doc is not nil", doc != nil)
			}

			// Subscription added
			slog.Info("Going to update subscribers to a document", "path", doc.GetReturnPath())
			dochandler.eventManager.NotifyDocumentUpdate(doc.GetReturnPath(), container.GetDocument(w, docname))
			slog.Info("Finished updating subscribers to a document", "path", doc.GetReturnPath())
			// Marshal the document's path.
			jsonMessage, err = json.Marshal(map[string]string{"uri": r.Context().Value(ContextFullPath("fullPath")).(string)})
			if err != nil {
				slog.Error("Errored while marshalling document's path", "error", err.Error())
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
			if existed {
				status = http.StatusOK
			} else {
				status = http.StatusCreated
			}
		}
	case http.MethodGet:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		slog.Info("Headers have been set in document get")
		var container interfaces.DocumentContainer
		container = dochandler.container
		if container == nil {
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
		} else {
			document := container.GetDocument(w, docname)
			if document == nil {
				msg := fmt.Sprintf(`"unable to retrieve document %s: not found"`, docname)
				http.Error(w, msg, http.StatusNotFound)
				return
			} else {
				jsonMessage, err = json.Marshal(document)
				if err != nil {
					slog.Error("Errored while marshalling document in document GET request", "error", err.Error())
					http.Error(w, `"internal server error"`, http.StatusInternalServerError)
					return
				}

				mode := r.URL.Query().Get("mode")
				if mode == "subscribe" {
					//w.Header().Set("Content-Type", "text/event-stream")
					providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
					//go dochandler.ServeHTTP(w, r, container.GetDocObject(docname).GetReturnPath(), providedtoken)
					dochandler.ServeHTTP(w, r, container.GetDocObject(docname).GetReturnPath(), providedtoken)

					//return
				} else {
					w.Header().Set("Content-Type", "application/json")
				}

				slog.Info("Still setting this status")
				status = http.StatusOK
			}
		}
	case http.MethodPost:
	case http.MethodDelete:
	default:
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Send a Created status response and the JSON data response.
	slog.Info("Still writing this header")
	w.WriteHeader(status)
	w.Write(jsonMessage)
}

func (dochandler *DocumentHandler) ServeHTTP(w http.ResponseWriter, r *http.Request, path, token string) {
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
	dochandler.eventManager.AddSubscriber(path, channel, ctx, token)
	defer dochandler.eventManager.RemoveSubscriber(path, channel, r.Context(), token)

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

// docBodyCheck is a helper function which handles the validating of a document body
// if the current request is a PUT or PATCH on a document. The schemaPath must be
// a non-empty string, and this function will return the body if it matches the schema.
func docBodyCheck(w http.ResponseWriter, rBody io.ReadCloser, schemaPath string) ([]byte, bool) {
	body, err := io.ReadAll(rBody)
	if err != nil {
		http.Error(w, `"unable to read body"`, http.StatusBadRequest)
		return nil, false
	}

	// JSON Schema validation.
	slog.Info("Here is the schema path", "schemaPath", schemaPath)

	var jsonValue jsondata.JSONValue
	if err := json.Unmarshal(body, &jsonValue); err != nil {
		http.Error(w, `"Invalid JSON"`, http.StatusBadRequest)
		return nil, false
	}

	slog.Info("This is the jsonvalue to be validated", "doc body", jsonValue)
	validator, err := validator.NewJSONSchemaValidator(schemaPath)
	if err != nil {
		http.Error(w, `"Failed to load schema"`, http.StatusBadRequest)
		return nil, false
	}

	slog.Info("This is the schema being validated against", "schema", &validator)
	// This does not give us the required error messages :/
	if err := jsonValue.Validate(validator.GetSchema()); err != nil {
		http.Error(w, `"JSON validation error"`, http.StatusBadRequest)
		return nil, false
	}

	return body, true
}

// Package handler implements functions for handling the request path and passing responsibility
// to the correct handler: handleColl, handleDB, handleDoc, or handleAuth. handleSSE is a special
// handler for dealing with subscriptions.
package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
)

// A CollectionHandler is a container of the current collection being operated on, the document
// containing the current collection, and a document factory for creating a new document as needed.
// CollectionHandler should only be instantiated inside of HandleDoc, and then HandleColl will
// operate on the CollectionHandler.
type CollectionHandler struct {
	doc                containers.Document
	coll               containers.DocumentContainer
	body               []byte
	docFactory         containers.DocumentFactory
	colFactory         containers.CollectionFactory
	eventmanager       EventManager
	username           string
	docslfactory       skiplistInterface.SkipListFactory[string, containers.Document]
	containerslfactory skiplistInterface.SkipListFactory[string, containers.DocumentContainer]
	schemaPath         string
}

// NewCollectionHandler creates a pointer to a new CollectionHandler with all of its fields initialized
// and returns that CollectionHandler to the caller. None of the parameters passed should be nil.
func NewCollectionHandler(docslfactory skiplistInterface.SkipListFactory[string, containers.Document], containerslfactory skiplistInterface.SkipListFactory[string, containers.DocumentContainer], doc containers.Document, coll containers.DocumentContainer, docFact containers.DocumentFactory, colFact containers.CollectionFactory, body []byte, em EventManager, username string, schemaPath string) *CollectionHandler {
	return &CollectionHandler{doc: doc, coll: coll, docFactory: docFact, colFactory: colFact, body: body, eventmanager: em, username: username, docslfactory: docslfactory, containerslfactory: containerslfactory, schemaPath: schemaPath}
}

// handleColl is a handler function which handles requests on collections, or passes on responsibility
// to the document that follows the collection in the path. The url path should be of the structure
// /{collname}/... where the collection is the first item in the path after a leading slash.
func (collhandler CollectionHandler) handleColl(w http.ResponseWriter, r *http.Request) {

	// Variables for writing the request response
	var status int
	var jsonMessage []byte
	var err error

	slog.Info("Handling collection now")

	// Getting the collection name from the path
	splitPath := strings.Split(r.URL.Path, "/")
	collname := splitPath[1]

	// Check if the collection is not the stopping place of the request, and pass on responsibilities
	if len(splitPath) >= 3 && (splitPath[2] != "" || r.Method == http.MethodPost) { // A document follows the collection in the path
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+collname) // URL paths should start with slash
		docname := splitPath[2]
		doc := collhandler.coll.GetDocObject(docname)
		slog.Info("Checking if document is nil", "docname", docname, "doc is nil", doc == nil)
		if doc == nil { // This is either an error stopping place, or the document is being created
			if r.Method == http.MethodDelete {
				if len(splitPath)%2 == 1 {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "not found", http.StatusNotFound)
					return
				} else {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "bad resource path", http.StatusNotFound)
					return
				}
			} else if (len(splitPath)%2 == 1 && splitPath[len(splitPath)-1] != "") || (len(splitPath)%2 == 0 && splitPath[len(splitPath)-1] == "") && r.Method == http.MethodGet {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "bad resource path", http.StatusBadRequest)
				return
			} else if r.Method == http.MethodGet { // wants to do something with future colls/docs
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, fmt.Sprintf("unable to retrieve document %s: not found", docname), http.StatusNotFound)
				return
			} else if len(splitPath)%2 == 0 && r.Method == http.MethodPatch {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "bad resource path", http.StatusBadRequest)
				return
			} else if len(splitPath)%2 == 1 && r.Method == http.MethodPost {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "unable to create document: not found", http.StatusNotFound)
				return
			} else if len(splitPath)%2 == 0 && r.Method == http.MethodPost {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "unable to create document: bad resource path", http.StatusBadRequest)
				return
			} else if r.Method == http.MethodPatch && splitPath[len(splitPath)-1] == "" {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "cannot PATCH collections", http.StatusBadRequest)
				return
			} else if len(splitPath) > 3 && splitPath[3] != "" && splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut { // trying to create a collection on nonexistent document
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, fmt.Sprintf("unable to create collection: unable to retrieve document %s: not found", docname), http.StatusNotFound)
				return
			} else if len(splitPath) == 3 && r.Method == http.MethodPatch {
				w.Header().Set("Access-Control-Allow-Origin", "*")
				w.Header().Set("Content-Type", "application/json")
				writeError(w, "not found", http.StatusNotFound)
				return
			} else {
				// Handle creating a new document.
				// Read the request body.
				body := collhandler.body
				slog.Info("This is the document body in handlecoll", "docbody", body, "body length", len(body))

				if body == nil {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "content type must be application/json", http.StatusBadRequest)
					return
				}

				if len(body) == 0 {
					w.Header().Set("Access-Control-Allow-Origin", "*")
					w.Header().Set("Content-Type", "application/json")
					writeError(w, "body is invalid JSON: unexpected end of JSON input", http.StatusBadRequest)
					return
				}
				// This sets the path which is returned on GET requests containing this document
				strippedBody := bytes.Trim(body, "'")
				fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
				fullPath = strings.TrimPrefix(fullPath, "/v1/")
				returnPath := fullPath[strings.Index(fullPath, "/"):]
				doc = collhandler.docFactory.CreateDocument(strippedBody, returnPath, fullPath, collhandler.username, collhandler.containerslfactory)
				slog.Info("Creating a nonexistent document", "docname", docname, "doc body", strippedBody)
			}
		} else if r.Method == http.MethodPut && splitPath[len(splitPath)-1] == docname { // FIXED: Need to add AND conditional or it messes up GETS on collections
			slog.Info("Overwriting document on put in handleColl")
			doc = collhandler.docFactory.CreateDocument(bytes.Trim(collhandler.body, "'"), doc.GetReturnPath(), doc.GetFullPath(), collhandler.username, collhandler.containerslfactory)
		}
		dochandler := NewDocumentHandler(collhandler.docslfactory, collhandler.containerslfactory, collhandler.coll, doc, collhandler.colFactory, collhandler.docFactory, collhandler.body, collhandler.eventmanager, collhandler.username, collhandler.schemaPath)
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+collname)
		slog.Info("Sending to handle document", "docname", docname, "doc is not nil", doc != nil)
		dochandler.handleDoc(w, r)
		return
	}

	slog.Info("Collection is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")
		slog.Info("Headers have been set in collection put")
		if collhandler.doc.GetCollection(collname) != nil {
			writeError(w, fmt.Sprintf("unable to create collection %s: exists", collname), http.StatusBadRequest)
			return
		} else {
			coll := collhandler.coll
			collhandler.doc.AddCollection(collname, coll)
			slog.Info("coll was added", "it is nil", collhandler.doc.GetCollection(collname) == nil)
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
		var coll containers.DocumentContainer
		coll = collhandler.coll
		if coll == nil {
			w.Header().Set("Content-Type", "application/json")
			writeError(w, "not found", http.StatusNotFound)
			return
		} else {
			// Check for intervals for range query
			queryParams := r.URL.Query()
			interval := queryParams.Get("interval")
			var low, high string

			if interval != "" {
				trimmedInterval := strings.Trim(interval, "[]")
				bounds := strings.Split(trimmedInterval, ",")
				if len(bounds) > 0 {
					low = bounds[0]
				}
				if len(bounds) > 1 {
					high = bounds[1]
				}
			}

			allDocs := coll.GetAllDocuments(w)
			filteredDocs := make([]containers.DocContent, 0)

			for _, doc := range allDocs {
				docName := doc.GetContentPath()[strings.LastIndex(doc.GetContentPath(), "/")+1:]
				if (low == "" || docName >= low) && (high == "" || docName <= high) {
					filteredDocs = append(filteredDocs, doc)
				}
			}

			jsonMessage, err = json.Marshal(filteredDocs) //Get all documents from the database.
			if err != nil {
				w.Header().Set("Content-Type", "application/json")
				slog.Error("Errored while marshalling all document's on a collection GET request", "error", err.Error())
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			// Check for subscription request
			mode := queryParams.Get("mode")
			if mode == "subscribe" {
				providedtoken := strings.TrimPrefix(r.Header.Get("Authorization"), "Bearer ")
				collhandler.eventmanager.ServeHTTP(w, r, collhandler.coll.GetFullPath(), providedtoken, collhandler.coll)
			} else {
				w.Header().Set("Content-Type", "application/json")
			}

			status = http.StatusOK
		}
	case http.MethodDelete:
		document := collhandler.doc
		if document == nil {
			writeError(w, "containing collection/document does not exist", http.StatusNotFound)
			return
		} else {
			if document.GetCollection(collname) == nil {
				writeError(w, "Document does not exist", http.StatusNotFound)
				return
			}

			document.DeleteCollection(collname)
			status = http.StatusOK
		}
	default:
		writeError(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// Send a Created status response and the JSON data response.
	w.WriteHeader(status)
	w.Write(jsonMessage)
}

package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/doccontainerinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/structures"
)

type DocumentHandler struct {
	container doccontainerinterface.DocumentContainer
	doc       documentinterface.Document
}

func NewDocumentHandler(doc documentinterface.Document) *DocumentHandler {
	return &DocumentHandler{doc: doc}
}

func (dochandler *DocumentHandler) HandleDoc(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling document now")
	splitPath := strings.Split(r.URL.Path, "/")
	cntname := splitPath[1]
	name := splitPath[2]
	if len(splitPath) > 3 { // need to send off to appropriate place
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+cntname+"/"+name) // should start with slash
		coll := dochandler.doc.GetCollection(name)
		collhandler := NewCollectionHandler(dochandler.doc, coll, structures.NewDocFactory())
		collhandler.HandleColl(w, r) // document will only be followed by collection
		return
	}

	slog.Info("Document is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		// Handle creating a new document.
		// Read the request body.
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, `"unable to read body"`, http.StatusBadRequest)
			return
		}

		if body == nil {
			http.Error(w, `"content type must be application/json"`, http.StatusBadRequest)
			return
		}

		if len(body) == 0 {
			http.Error(w, `"body is invalid JSON: unexpected end of JSON input"`, http.StatusBadRequest)
			return
		}

		// Get the database, create a new document, and add the document to the database.
		// TO-DO: Need to have a way to check for the collection if don't use serve mux per object way
		container := dochandler.container
		if container == nil {
			http.Error(w, `"containing collection/document does not exist"`, http.StatusNotFound)
			return
		} else {
			existed := false
			if container.GetDocument(w, name) != nil {
				existed = true
			}
			doc := dochandler.doc
			//doc.NewServeMux(name, router.handleDoc)
			container.AddDocument(name, doc)

			// Marshal the document's path.
			jsonMessage, err = json.Marshal(map[string]string{"uri": r.Context().Value("fullPath").(string)})
			if err != nil {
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
		var container doccontainerinterface.DocumentContainer
		container = dochandler.container
		if container == nil {
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
		} else {
			document := container.GetDocument(w, name)
			if document == nil {
				msg := fmt.Sprintf(`"unable to retrieve document %s: not found"`, name)
				http.Error(w, msg, http.StatusNotFound)
				return
			} else {
				jsonMessage, err = json.Marshal(document)
				if err != nil {
					http.Error(w, `"internal server error"`, http.StatusInternalServerError)
					return
				}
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
	w.WriteHeader(status)
	w.Write(jsonMessage)
}

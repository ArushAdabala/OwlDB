package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/structures"
)

type CollectionHandler struct {
	doc        interfaces.Document
	coll       interfaces.DocumentContainer
	docFactory interfaces.DocumentFactory
}

func NewCollectionHandler(doc interfaces.Document, coll interfaces.DocumentContainer, docFact interfaces.DocumentFactory) *CollectionHandler {
	return &CollectionHandler{doc: doc, coll: coll, docFactory: docFact}
}

func (collhandler CollectionHandler) HandleColl(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling collection now")
	splitPath := strings.Split(r.URL.Path, "/")
	collname := splitPath[1]
	if len(splitPath) >= 3 && splitPath[2] != "" { // document following collection in path
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+collname) // should start with slash
		docname := splitPath[2]
		doc := collhandler.coll.GetDocObject(docname)
		slog.Info("Checking if document is nil", "docname", docname, "doc is nil", doc == nil)
		if doc == nil {
			if len(splitPath) > 3 && splitPath[3] != "" && r.Method == http.MethodGet { // wants to do something with future colls/docs
				http.Error(w, fmt.Sprintf(`"unable to retrieve document %s: not found"`, docname), http.StatusNotFound) // TO-DO: still technically incorrect, i fear that errors are recursive as well
				return
			} else if len(splitPath) > 3 && splitPath[3] != "" && splitPath[len(splitPath)-1] == "" && r.Method == http.MethodPut { // trying to create a collection on nonexistent document
				http.Error(w, fmt.Sprintf(`"unable to create collection: unable to retrieve document %s: not found"`, docname), http.StatusNotFound)
				return
			} else if len(splitPath) == 3 {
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
				strippedBody := bytes.Trim(body, "'")
				fullPath := r.Context().Value(ContextFullPath("fullPath")).(string)
				fullPath = strings.TrimPrefix(fullPath, "/v1/")
				returnPath := fullPath[strings.Index(fullPath, "/"):]
				doc = collhandler.docFactory.CreateDocument(strippedBody, returnPath)
				slog.Info("Creating a nonexistent document", "docname", docname, "doc body", strippedBody)
			}
		}
		dochandler := NewDocumentHandler(collhandler.coll, doc, structures.NewCollFactory())
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+collname)
		slog.Info("Sending to handle document", "docname", docname, "doc is not nil", doc != nil)
		dochandler.HandleDoc(w, r)
		return
	}
	slog.Info("Collection is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		if collhandler.doc.GetCollection(collname) != nil { // TO-DO: need to get the collection from the appropriate document actually
			http.Error(w, fmt.Sprintf(`"unable to create collection %s: exists"`, collname), http.StatusBadRequest)
			return
		} else {
			// TO-DO: Create a new collection and add it to appropriate document.
			coll := collhandler.coll
			//db.NewServeMux(name, router.handleDB)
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

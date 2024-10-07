package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

type CollectionHandler struct {
	doc        documentinterface.Document
	coll       databaseinterface.DocumentContainer
	docFactory documentinterface.DocumentFactory
}

func NewCollectionHandler(coll databaseinterface.DocumentContainer) *CollectionHandler {
	return &CollectionHandler{coll: coll}
}

func (collhandler CollectionHandler) HandleColl(w http.ResponseWriter, r *http.Request, prevPath string) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling collection now")
	splitPath := strings.Split(r.URL.Path, "/")
	name := splitPath[1]
	if len(splitPath) > 3 && splitPath[3] != "" {
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+name) // should start with slash
		slog.Info("Sending to handle document")
		doc := collhandler.coll.GetDocObject(splitPath[2])
		if doc == nil {
			if len(splitPath) > 3 && splitPath[3] != "" { // wants to do something with future colls/docs
				http.Error(w, fmt.Sprintf(`"unable to retrieve document %s: not found"`, splitPath[2]), http.StatusNotFound) // TO-DO: still technically incorrect, i fear that errors are recursive as well
				return
			} else if len(splitPath) > 3 && splitPath[3] == "" { // malformed request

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
				collhandler.docFactory.CreateDocument(body)
			}
		}
		dochandler := NewDocumentHandler(doc)
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+name)
		dochandler.HandleDoc(w, r)
		return
	}
	slog.Info("Collection is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		if collhandler.doc.GetCollection(name) != nil { // TO-DO: need to get the collection from the appropriate document actually
			http.Error(w, fmt.Sprintf(`"unable to create collection %s: exists"`, name), http.StatusBadRequest)
			return
		} else {
			// TO-DO: Create a new collection and add it to appropriate document.
			db := router.dbfactory.CreateDatabase()
			//db.NewServeMux(name, router.handleDB)
			router.odb.AddDatabase(name, db)

			jsonMessage, err = json.Marshal(map[string]string{"uri": prevPath + r.URL.Path})
			if err != nil {
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			status = http.StatusCreated
		}
	case http.MethodGet:
		var db databaseinterface.Database
		db = router.odb.GetDatabase(name)
		if db == nil {
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
		} else {
			jsonMessage, err = json.Marshal(db.GetAllDocuments(w)) //Get all documents from the database.
			if err != nil {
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

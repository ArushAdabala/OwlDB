package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
)

func (router Router) handleDoc(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error
	splitPath := strings.Split(r.URL.Path, "/")

	switch r.Method {
	case http.MethodPut:
		// Handle creating a new document.
		// Read the request body.
		body, err := io.ReadAll(r.Body)
		if err != nil {
			http.Error(w, "unable to read body", http.StatusBadRequest)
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
		db := router.odb.GetDatabase(splitPath[2])
		if db == nil {
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
		} else {
			existed := false
			if db.GetDocument(w, splitPath[3]) != nil {
				existed = true
			}
			doc := router.docfactory.CreateDocument(body)
			db.AddDocument(splitPath[3], doc)

			// Marshal the document's path.
			jsonMessage, err = json.Marshal(map[string]string{"uri": r.URL.Path})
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
		var db databaseinterface.Database
		db = router.odb.GetDatabase(splitPath[2])
		if db == nil {
			http.Error(w, `"not found"`, http.StatusNotFound)
			return
		} else {
			document := db.GetDocument(w, splitPath[len(splitPath)-1])
			if document == nil {
				msg := fmt.Sprintf(`"unable to retrieve document %s: not found"`, splitPath[len(splitPath)-1])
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

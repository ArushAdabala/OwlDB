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
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
)

type DatabaseHandler struct {
	owldb      odbInterface.OwlDB
	db         doccontainerinterface.DocumentContainer
	docFactory documentinterface.DocumentFactory
}

func NewDatabaseHandler(owldb odbInterface.OwlDB, db doccontainerinterface.DocumentContainer, docFact documentinterface.DocumentFactory) *DatabaseHandler {
	return &DatabaseHandler{owldb: owldb, db: db, docFactory: docFact}
}

func (db *DatabaseHandler) NewServeMux(name string, dbfunc func(http.ResponseWriter, *http.Request)) *http.ServeMux {
	mux := http.NewServeMux()
	mux.HandleFunc(fmt.Sprintf("/%s/", name), dbfunc) // not sure if this self invocation is what we want
	return mux
}

func (dbhandler *DatabaseHandler) HandleDB(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error
	slog.Info("Handling database now")
	splitPath := strings.Split(r.URL.Path, "/")
	name := splitPath[1]    // starts with slash so name is at index 1
	if len(splitPath) > 2 { // database must be followed by document
		slog.Info("Sending to handle document")
		doc := dbhandler.db.GetDocObject(splitPath[2])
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
				dbhandler.docFactory.CreateDocument(body)
			}
		}
		dochandler := NewDocumentHandler(doc)
		r.URL.Path = strings.TrimPrefix(r.URL.Path, "/"+name)
		dochandler.HandleDoc(w, r)
		return
	}

	slog.Info("Database is end of the path, so processing it now")
	switch r.Method {
	case http.MethodPut:
		if dbhandler.owldb.GetDatabase(name) != nil {
			http.Error(w, fmt.Sprintf(`"unable to create database %s: exists"`, name), http.StatusBadRequest)
			return
		} else {
			// Add the created database to OwlDB.
			//db.NewServeMux(name, router.handleDB)
			dbhandler.owldb.AddDatabase(name, dbhandler.db)

			jsonMessage, err = json.Marshal(map[string]string{"uri": r.Context().Value("fullPath").(string)})
			if err != nil {
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			status = http.StatusCreated
		}
	case http.MethodGet:
		var db doccontainerinterface.DocumentContainer
		db = dbhandler.owldb.GetDatabase(name)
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

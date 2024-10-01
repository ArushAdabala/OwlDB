package handler

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"strings"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/parsing"
)

const (
	DATABASE   = 0
	DOCUMENT   = 1
	COLLECTION = 2
)

// Holds the OwlDB instance factories to create database and document.
type Router struct {
	odb        odbInterface.OwlDB
	dbfactory  databaseinterface.DatabaseFactory
	docfactory documentinterface.DocumentFactory
}

// Initializes a new Router with input factories and returns a HTTP handler.
func New(odbfactory odbInterface.OwlDBFactory, dbfactory databaseinterface.DatabaseFactory, docfactory documentinterface.DocumentFactory) http.Handler {
	odb := odbfactory.CreateOwlDB()

	// Initialize Router with the OwlDB instance and factories.
	router := Router{
		odb:        odb,
		dbfactory:  dbfactory,
		docfactory: docfactory,
	}

	// Create a ServeMux to handle HTTP requests.
	mux := http.NewServeMux()
	mux.HandleFunc("/v1/", router.route)
	mux.HandleFunc("/auth", router.handleAuth)

	return mux
}

// Handle HTTP requests based on method and path length.
func (router Router) route(w http.ResponseWriter, r *http.Request) {
	if r.Method == http.MethodOptions {
		// Handle OPTIONS requests. Allowable origins, methods, and handlers.
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Allow", "GET, PUT")
		w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.WriteHeader(http.StatusOK)
	}

	// Header for all other requests
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	var jsonMessage []byte // JSON data response.
	var status int         // HTTP status code.
	//var err error

	splitPath := strings.Split(r.URL.Path, "/")
	parseInfo := parsing.ParseRequest(r.URL.Path, splitPath, r.Method)
	if parseInfo.Errored {
		http.Error(w, parseInfo.ErrString, parseInfo.Status)
		return
	}

	if parseInfo.Datatype == DATABASE {
		router.handleDB(w, r)
	} else if parseInfo.Datatype == DOCUMENT {
		router.handleDoc(w, r)
	} else { // datatype is a collection
		router.handleColl(w, r)
	}

	// Send a Created status response and the JSON data response.
	w.WriteHeader(status)
	w.Write(jsonMessage)

}

func (router Router) handleAuth(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

func (router Router) handleDB(w http.ResponseWriter, r *http.Request) {
	var status int
	var jsonMessage []byte
	var err error
	splitPath := strings.Split(r.URL.Path, "/")

	switch r.Method {
	case http.MethodPut:
		if router.odb.GetDatabase(splitPath[2]) != nil {
			msg := fmt.Sprintf(`"unable to create database %s: exists"`, splitPath[2])
			http.Error(w, msg, http.StatusBadRequest)
			return
		} else {
			// Create a new database and add it to OwlDB.
			db := router.dbfactory.CreateDatabase()
			router.odb.AddDatabase(splitPath[2], db)

			jsonMessage, err = json.Marshal(map[string]string{"uri": r.URL.Path})
			if err != nil {
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			status = http.StatusCreated
		}
	case http.MethodGet:
		var db databaseinterface.Database
		db = router.odb.GetDatabase(splitPath[2])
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

func (router Router) handleColl(w http.ResponseWriter, r *http.Request) {
	panic("not implemented")
}

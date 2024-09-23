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
)

type Router struct {
	odb        odbInterface.OwlDB
	dbfactory  databaseinterface.DatabaseFactory
	docfactory documentinterface.DocumentFactory
}

func New(odbfactory odbInterface.OwlDBFactory, dbfactory databaseinterface.DatabaseFactory, docfactory documentinterface.DocumentFactory) http.Handler {
	odb := odbfactory.CreateOwlDB()

	router := Router{
		odb:        odb,
		dbfactory:  dbfactory,
		docfactory: docfactory,
	}

	mux := http.NewServeMux()
	mux.HandleFunc("/v1/", router.route)

	return mux
}

func (router Router) route(w http.ResponseWriter, r *http.Request) {
	var jsonMessage []byte
	var status int
	var err error
	path := strings.Split(r.URL.Path, "/") // We need to always return the original passed path
	if strings.Contains(r.URL.EscapedPath(), "//") && !strings.Contains(r.URL.Path, "///") {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		http.Error(w, `"bad path: // not allowed"`, http.StatusBadRequest)
		return
	} else {
		switch r.Method {
		case http.MethodGet:
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Content-Type", "application/json")

			var db databaseinterface.Database
			db = router.odb.GetDatabase(path[2])
			if db == nil {
				http.Error(w, `"not found"`, http.StatusNotFound)
				return
			} else {
				if len(path) == 4 && path[3] == "" { // Checking that GET database request has trailing slash
					jsonMessage, err = json.Marshal(db.GetAllDocuments(w))
					if err != nil {
						http.Error(w, `"internal server error"`, http.StatusInternalServerError)
						return
					}
					status = http.StatusOK
				} else if len(path) == 4 && path[3] != "" { // Checks that GET document does not have a trailing slash
					document := db.GetDocument(w, path[3])
					if document == nil {
						msg := fmt.Sprintf(`"unable to retrieve document %s: not found"`, path[3])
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
				} else { // This will have more conditionals when we add collection GETs
					http.Error(w, `"bad resource path"`, http.StatusBadRequest)
					status = http.StatusBadRequest
				}
			}
		case http.MethodPut:
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Content-Type", "application/json")

			var db databaseinterface.Database

			if len(path) == 3 { // calling PUT on a database
				name := path[2]
				if router.odb.GetDatabase(name) != nil {
					msg := fmt.Sprintf(`"unable to create database %s: exists"`, name)
					http.Error(w, msg, http.StatusBadRequest)
					return
				} else {
					db = router.dbfactory.CreateDatabase()
					router.odb.AddDatabase(name, db)

					jsonMessage, err = json.Marshal(map[string]string{"uri": r.URL.Path})
					if err != nil {
						http.Error(w, `"internal server error"`, http.StatusInternalServerError)
						return
					}

					status = http.StatusCreated
				}
			} else if len(path) == 4 { // calling PUT on a document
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

				db = router.odb.GetDatabase(path[2])
				if db == nil {
					http.Error(w, `"not found"`, http.StatusNotFound)
					return
				} else {
					existed := false
					if db.GetDocument(w, path[3]) != nil {
						existed = true
					}
					doc := router.docfactory.CreateDocument(body)
					db.AddDocument(path[3], doc)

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
			} else if len(path) >= 4 && path[len(path)-1] == "" { // Extra slashes past an attempted document request
				http.Error(w, "\"unable to create collection: bad resource path\"", http.StatusBadRequest)
				status = http.StatusBadRequest
			}
		case http.MethodOptions:
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Allow", "GET, PUT")
			w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusOK)
		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
	w.WriteHeader(status)
	w.Write(jsonMessage)

}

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
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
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

type jsondocument struct {
	path    string
	content jsondata.JSONValue
	meta    struct {
		CreatedBy      string
		CreatedAt      int
		LastModifiedBy string
		LastModifiedAt int
	}
}

func (router Router) route(w http.ResponseWriter, r *http.Request) {
	var jsonMessage []byte
	var status int
	var err error
	path := strings.Split(r.URL.Path, "/") // We need to always return the original passed path
	if strings.Contains(r.URL.Path, "//") && !strings.Contains(r.URL.Path, "///") {
		http.Error(w, `"bad path: // not allowed"`, http.StatusBadRequest)
		jsonMessage, err = json.Marshal("bad path: // not allowed")
		if err != nil {
			// This should never happen
			slog.Error("error marshaling error", "error", err)
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}
		status = http.StatusBadRequest
	} else {
		slog.Info("we are here becasue we dont know hot o wocode")
		switch r.Method {
		case http.MethodOptions:
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Allow", "GET, PUT")
			w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
			w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
			w.WriteHeader(http.StatusOK)
		case http.MethodGet:
			w.Header().Set("Access-Control-Allow-Origin", "*")
			w.Header().Set("Content-Type", "application/json")

			var db databaseinterface.Database
			db = router.odb.GetDatabase(path[2])
			if db == nil {
				jsonMessage, err = json.Marshal("not found")
				if err != nil {
					// This should never happen
					slog.Error("error marshaling error", "error", err)
					http.Error(w, `"internal server error"`, http.StatusInternalServerError)
					return
				}
				status = http.StatusNotFound
			} else {
				if len(path) == 4 && path[3] == "" { // Checking that GET database request has trailing slash
					slog.Info("route: received request", "Method", r.Method, "URL", r.URL.Path)
					docList := make([]map[string]any, 0)

					documents := db.GetAllDocuments()
					for docName, document := range documents {
						var jsonVal jsondata.JSONValue
						err := json.Unmarshal(document.GetContent(), &jsonVal)
						if err != nil {
							slog.Error("getAllDocuments: error unmarshaling Document", "Name", docName, "error", err)
							http.Error(w, `"internal server error"`, http.StatusInternalServerError)
							return
						}

						jsonDoc := map[string]any{
							"path": "/" + docName,
							"doc":  jsonVal,
							"meta": map[string]any{
								"CreatedBy":      document.GetCreatedBy(),
								"CreatedAt":      document.GetCreatedAt(),
								"LastModifiedBy": document.GetLastModifiedBy(),
								"LastModifiedAt": document.GetLastModifiedAt(),
							},
						}
						docList = append(docList, jsonDoc)
					}

					jsonMessage, err = json.Marshal(docList)
					if err != nil {
						slog.Error("getDatabase: error marshaling Database", "Name", path[2], "error", err)
						http.Error(w, `"internal server error"`, http.StatusInternalServerError)
						return
					}
					slog.Info("route: received request", "Method", r.Method, "URL", r.URL.Path, "Length", len(path))
					status = http.StatusOK
				} else if len(path) == 4 && path[3] != "" { // Checks that GET document does not have a trailing slash
					document := db.GetDocument(path[3])
					if document == nil {
						msg := fmt.Sprintf("unable to retrieve document %s: not found", path[3])
						jsonMessage, err = json.Marshal(msg)
						if err != nil {
							// This should never happen
							slog.Error("error marshaling error", "error", err)
							http.Error(w, `"internal server error"`, http.StatusInternalServerError)
							return
						}
						status = http.StatusNotFound
					} else {
						var jsonVal jsondata.JSONValue
						err := json.Unmarshal(document.GetContent(), &jsonVal)
						if err != nil {
							slog.Error("retrieveToDo: error unmarshaling Document", "Name", path[3], "error", err)
							http.Error(w, `"internal server error"`, http.StatusInternalServerError)
							return
						}

						jsonDoc := map[string]any{
							"path": "/" + path[3],
							"doc":  jsonVal,
							"meta": map[string]any{
								"CreatedBy":      document.GetCreatedBy(),
								"CreatedAt":      document.GetCreatedAt(),
								"LastModifiedBy": document.GetLastModifiedBy(),
								"LastModifiedAt": document.GetLastModifiedAt(),
							},
						}

						jsonMessage, err = json.Marshal(jsonDoc)
						if err != nil {
							// This should never happen
							slog.Error("getDocument: error marshaling Document", "Name", path[3], "error", err)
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
			slog.Info("this is regular path and escaped path", "Path", r.URL.Path, "Escaped", r.URL.EscapedPath())

			var db databaseinterface.Database

			if len(path) == 3 { // calling PUT on a database
				name := path[2]
				if router.odb.GetDatabase(name) != nil {
					msg := fmt.Sprintf("unable to create database %s: exists", name)
					jsonMessage, err = json.Marshal(msg)
					if err != nil {
						// This should never happen
						slog.Error("putDatabase: error marshaling Database", "Name", name, "error", err)
						http.Error(w, `"internal server error"`, http.StatusInternalServerError)
						return
					}
					status = http.StatusBadRequest
				} else {
					db = router.dbfactory.CreateDatabase()
					router.odb.AddDatabase(name, db)
					jsonMessage, err = json.Marshal(map[string]string{"uri": r.URL.Path})

					if err != nil {
						slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
						http.Error(w, `"internal server error"`, http.StatusInternalServerError)
						return
					}
					status = http.StatusCreated
				}
			} else if len(path) == 4 { // calling PUT on a document
				body, err := io.ReadAll(r.Body)
				if err != nil {
					http.Error(w, "unable to read body", http.StatusBadRequest)
				}
				db = router.odb.GetDatabase(path[2])
				if db == nil {
					jsonMessage, err = json.Marshal("containing collection/document does not exist")
					if err != nil {
						// This should never happen
						slog.Error("putDatabase: error marshaling Database", "error", err)
						http.Error(w, `"internal server error"`, http.StatusInternalServerError)
						return
					}
					status = http.StatusNotFound
				} else {
					existed := false
					if db.GetDocument(path[3]) != nil {
						existed = true
					}
					doc := router.docfactory.CreateDocument(body)
					db.AddDocument(path[3], doc)

					jsonMessage, err = json.Marshal(map[string]string{"uri": r.URL.Path})
					if err != nil {
						slog.Error("retrieveToDo: error marshaling Database", "Name", path[3], "error", err)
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

		default:
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
		}
	}
	slog.Info("get here or square up")
	w.WriteHeader(status)
	w.Write(jsonMessage)

}

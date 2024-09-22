package handler

import (
	"encoding/json"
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
	var err error
	path := strings.Split(r.URL.Path, "/")

	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		var db databaseinterface.Database
		db = router.odb.GetDatabase(path[2])
		if len(path) == 4 && path[3] == "" {
			slog.Info("route: received request", "Method", r.Method, "URL", r.URL.Path)
			docList := make([]map[string]any, 0)

			documents := db.GetAllDocuments()
			for docName, document := range documents {
				var jsonVal jsondata.JSONValue
				err := json.Unmarshal(document.GetContent(), &jsonVal)
				if err != nil {
					slog.Error("retrieveToDo: error unmarshaling Document", "Name", docName, "error", err)
					http.Error(w, `"internal server error"`, http.StatusInternalServerError)
					return
				}

				jsonDoc := map[string]any{
					"path":    r.URL.Path,
					"content": jsonVal,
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
				slog.Error("retrieveToDo: error marshaling Database", "Name", path[2], "error", err)
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
			slog.Info("route: received request", "Method", r.Method, "URL", r.URL.Path, "Length", len(path))
		} else if len(path) == 4 && path[3] != "" {
			document := db.GetDocument(path[3])

			var jsonVal jsondata.JSONValue
			err := json.Unmarshal(document.GetContent(), &jsonVal)
			if err != nil {
				slog.Error("retrieveToDo: error unmarshaling Document", "Name", path[3], "error", err)
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}

			jsonDoc := map[string]any{
				"path":    r.URL.Path,
				"content": jsonVal,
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
				slog.Error("retrieveToDo: error marshaling Document", "Name", path[3], "error", err)
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
		} else {
			http.Error(w, "Invalid path", http.StatusBadRequest)
		}
	case http.MethodPut:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		var db databaseinterface.Database

		if len(path) == 3 {

			db = router.dbfactory.CreateDatabase()
			router.odb.AddDatabase(path[2], db)
			jsonMessage, err = json.Marshal(map[string]string{"uri": r.URL.Path})
			if err != nil {
				slog.Error("retrieveToDo: error marshaling Database", "Name", path[2], "error", err)
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
		} else if len(path) == 4 {
			body, err := io.ReadAll(r.Body)
			if err != nil {
				http.Error(w, "unable to read body", http.StatusBadRequest)
			}

			db = router.odb.GetDatabase(path[2])

			doc := router.docfactory.CreateDocument(body)
			db.AddDocument(path[3], doc)

			jsonMessage, err = json.Marshal(map[string]string{"uri": r.URL.Path})
			if err != nil {
				slog.Error("retrieveToDo: error marshaling Database", "Name", path[3], "error", err)
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
		} else {
			http.Error(w, "Invalid path", http.StatusBadRequest)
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

	w.WriteHeader(http.StatusCreated)
	w.Write(jsonMessage)

}

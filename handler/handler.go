package handler

import (
	"encoding/json"
	"fmt"
	"log/slog"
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
	var jsondata []byte
	var status int
	var err error
	path := strings.Split(r.URL.Path, "/")
	//print length of path

	switch r.Method {
	case http.MethodGet:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		var db databaseinterface.Database
		db = router.odb.GetDatabase(path[2])
		if len(path) == 4 && path[3] == "" { // Checking that GET database request has trailing slash
			slog.Info("route: received request", "Method", r.Method, "URL", r.URL.Path)
			docList := make([]string, 0)

			documents := db.GetAllDocuments()
			for doc, document := range documents {
				content := document.GetContent()
				slog.Info("getDatabase: retrieved document", "Name", doc, "Content", content)
				docList = append(docList, content)
			}
			jsondata, err = json.Marshal(docList)
			if err != nil {
				slog.Error("getDatabase: error marshaling Database", "Name", path[2], "error", err)
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
			slog.Info("route: received request", "Method", r.Method, "URL", r.URL.Path, "Length", len(path))
			status = http.StatusCreated
		} else if len(path) == 4 && path[3] != "" { // Checks that GET document does not have a trailing slash
			document := db.GetDocument(path[3])

			content := document.GetContent()

			jsondata, err = json.Marshal(content)
			if err != nil {
				// This should never happen
				slog.Error("retrieveToDo: error marshaling Document", "Name", path[3], "error", err)
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
			status = http.StatusCreated
		} else { // This will have more conditionals when we add collection GETs
			http.Error(w, "bad resource path", http.StatusBadRequest)
			status = http.StatusBadRequest
		}
	case http.MethodPut:
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Content-Type", "application/json")

		var db databaseinterface.Database

		if len(path) == 3 { // calling PUT on a database
			name := path[2]
			if router.odb.GetDatabase(name) != nil {
				msg := fmt.Sprintf("unable to create database %s: exists", name)
				jsondata, err = json.Marshal(msg)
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
				jsondata, err = json.Marshal(map[string]string{"uri": r.URL.EscapedPath()})
				if err != nil {
					slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
					http.Error(w, `"internal server error"`, http.StatusInternalServerError)
					return
				}
				status = http.StatusCreated
			}
		} else if len(path) == 4 { // calling PUT on a document
			db = router.odb.GetDatabase(path[2])

			doc := router.docfactory.CreateDocument("name")
			db.AddDocument(path[3], doc)

			jsondata, err = json.Marshal(map[string]string{"uri": r.URL.EscapedPath()})
			if err != nil {
				slog.Error("retrieveToDo: error marshaling Database", "Name", path[3], "error", err)
				http.Error(w, `"internal server error"`, http.StatusInternalServerError)
				return
			}
		} else if len(path) > 4 && path[3] != "" { // Extra slashes past an attempted document request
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

	w.WriteHeader(status)
	w.Write(jsondata)

}

package database

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

type owlDB struct {
	mu    sync.Mutex
	owlDB map[string]*Database
}

// do we like this?
type Database struct {
	mu        sync.Mutex
	Documents map[string]*document.Document
}

// func New() http.Handler {
// 	owldb := owlDB{
// 		owlDB: make(map[string]*Database, 0),
// 	}

// 	db := Database{
// 		Documents: make(map[string]*document.Document, 0),
// 	}

// 	mux := http.NewServeMux()
// 	mux.HandleFunc("PUT /v1/{database}", db.Add)
// 	mux.HandleFunc("GET /v1/{database}/", db.Get)
// 	mux.HandleFunc("OPTIONS /v1/{database}", owldb.options)
// 	mux.HandleFunc("PUT /v1/{database}/{document}", owldb.addDocument)
// 	mux.HandleFunc("GET /v1/{database}/{document}", owldb.getDocument)
// 	mux.HandleFunc("OPTIONS /v1/{database}/{document}", owldb.optionsDoc)

// 	return mux
// }

func (odb *owlDB) Add(w http.ResponseWriter, r *http.Request) {
	//add docstring
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 3 {
		slog.Error("addDatabase: invalid path", "path", path)
		http.Error(w, `"invalid Database Name"`, http.StatusBadRequest)
		return
	}

	name := path[2]

	odb.mu.Lock()
	defer odb.mu.Unlock()

	slog.Info("createDatabase", "name", name)

	db := &Database{
		Documents: make(map[string]*document.Document, 0),
	}

	if _, ok := odb.owlDB[name]; !ok {
		odb.owlDB[name] = db
		// Return path to the client
		jsonPath, err := json.Marshal(map[string]string{"uri": r.URL.Path})
		if err != nil {
			// This should never happen
			slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusCreated)
		w.Write(jsonPath)
	} else {
		uncoded := fmt.Sprintf("unable to create database %s: exists", name)
		errString, err := json.Marshal(uncoded)
		if err != nil {
			// This should never happen
			slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return
		}

		w.WriteHeader(http.StatusBadRequest)
		w.Write(errString)
	}
}

func (odb *owlDB) Get(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 4 {
		slog.Error("addDatabase: invalid path", "path", path)
		http.Error(w, `"invalid Database Name"`, http.StatusBadRequest)
		return
	}

	name := path[2]

	odb.owlDB[name].mu.Lock()
	defer odb.owlDB[name].mu.Unlock()

	slog.Info("getDatabase", "name", name)

	docList := make([]map[string]any, 0)
	for docName, document := range odb.owlDB[name].Documents {
		currDoc := make(map[string]any)
		currDoc["path"] = "/" + docName

		var jsonVal jsondata.JSONValue
		err := json.Unmarshal(odb.owlDB[name].Documents[docName].Content, &jsonVal)
		if err != nil {
			http.Error(w, "unable to read content", http.StatusBadRequest)
		}

		currDoc["doc"] = jsonVal
		currDoc["meta"] = document.Metadata
		docList = append(docList, currDoc)
	}
	jsonDoc, err := json.Marshal(docList)

	if err != nil {
		// This should never happen
		slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(jsonDoc)
}

// options handles the OPTIONS request for the /todos resource
func (odb *owlDB) Options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Allow", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

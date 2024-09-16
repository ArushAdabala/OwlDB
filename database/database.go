package database

import (
	"encoding/json"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

type owlDB struct {
	mu    sync.Mutex
	owlDB map[string]*database
}

// do we like this?
type database struct {
	mu        sync.Mutex
	documents map[string]*document.Document
}

func New() http.Handler {
	owldb := owlDB{
		owlDB: make(map[string]*database, 0),
	}

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v1/{database}", owldb.addDatabase)
	mux.HandleFunc("GET /v1/{database}/", owldb.getDatabase)
	mux.HandleFunc("OPTIONS /v1/{database}", owldb.options)
	mux.HandleFunc("PUT /v1/{database}/{document}", owldb.addDocument)
	mux.HandleFunc("GET /v1/{database}/{document}", owldb.getDocument)
	mux.HandleFunc("OPTIONS /v1/{database}/{document}", owldb.optionsDoc)

	return mux
}

func (odb *owlDB) addDatabase(w http.ResponseWriter, r *http.Request) {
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

	db := database{
		documents: make(map[string]*document.Document, 0),
	}

	if _, ok := odb.owlDB[name]; !ok {
		odb.owlDB[name] = &db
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

func (odb *owlDB) addDocument(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 4 {
		slog.Error("addDatabase: invalid path", "path", path)
		http.Error(w, `"invalid Document Name"`, http.StatusBadRequest)
		return
	}

	dbName := path[2]
	docName := path[3]

	odb.owlDB[dbName].mu.Lock()
	defer odb.owlDB[dbName].mu.Unlock()

	_, dbok := odb.owlDB[docName].documents[docName]
	if !dbok {
		http.Error(w, `"Document Already Exists"`, http.StatusBadRequest)
	}

	_, docok := odb.owlDB[docName].documents[docName]
	if docok {
		http.Error(w, `"Document Already Exists"`, http.StatusBadRequest)
	}

	body, err := io.ReadAll(r.Body)
	if err != nil {
		http.Error(w, "unable to read body", http.StatusBadRequest)
	}

	md := document.Metadata{
		CreatedBy:      "",
		CreatedAt:      5,
		LastModifiedBy: "",
		LastModifiedAt: 5,
	}

	odb.owlDB[dbName].documents[docName] = &document.Document{
		Content:     body,
		Collections: make(map[string]document.Collection),
		Metadata:    md,
	}

	jsonPath, err := json.Marshal(map[string]string{"uri": r.URL.Path})

	if err != nil {
		slog.Error("retrieveToDo: error marshaling Document", "Name", docName, "error", err)
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(jsonPath)
}

func (odb *owlDB) getDocument(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 4 {
		slog.Error("addDatabase: invalid path", "path", path)
		http.Error(w, `"invalid Document Name"`, http.StatusBadRequest)
		return
	}

	dbName := path[2]
	docName := path[3]

	odb.owlDB[dbName].documents[docName].Mu.Lock()
	defer odb.owlDB[dbName].documents[docName].Mu.Unlock()

	var jsonVal jsondata.JSONValue
	err := json.Unmarshal(odb.owlDB[dbName].documents[docName].Content, &jsonVal)
	if err != nil {
		http.Error(w, "unable to read content", http.StatusBadRequest)
	}

	newDoc := map[string]any{
		"path":     r.URL.Path,
		"doc":      jsonVal,
		"metadata": odb.owlDB[dbName].documents[docName].Metadata,
	}

	jsonDoc, err := json.Marshal(newDoc)
	if err != nil {
		// This should never happen
		slog.Error("retrieveToDo: error marshaling Document", "Name", docName, "error", err)
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(jsonDoc)
}

func (odb *owlDB) getDatabase(w http.ResponseWriter, r *http.Request) {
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
	for docName, document := range odb.owlDB[name].documents {
		currDoc := make(map[string]any)
		currDoc["path"] = "/" + docName

		var jsonVal jsondata.JSONValue
		err := json.Unmarshal(odb.owlDB[name].documents[docName].Content, &jsonVal)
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
func (odb *owlDB) options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Allow", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

func (odb *owlDB) optionsDoc(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Allow", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

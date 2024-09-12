package database

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"../document"
)

type owlDB struct {
	mu    sync.Mutex
	owlDB map[string][]*document.Document
}

func New() http.Handler {
	owldb := owlDB{
		owlDB: make(map[string][]*document.Document),
	}

	slog.Info("server made")

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v1/{database}", owldb.addDatabase)
	//mux.HandleFunc("PUT /(.*)", owldb.addDatabase)
	//mux.HandleFunc("GET /(.*)/(.*)", owldb.getDocument)
	//mux.HandleFunc("PUT /(.*)/(.*)", owldb.addDocument)

	return mux
}

func (odb *owlDB) addDatabase(w http.ResponseWriter, r *http.Request) {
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

	odb.owlDB[name] = make([]*document.Document, 0)

	// Return ToDo to the client
	jsonPath, err := json.Marshal(path)

	if err != nil {
		// This should never happen
		slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(jsonPath)
}

// func (db *database) Upsert[K cmp.Ordered, V any](key K, check UpdateCheck[K, V]) (updated bool, err error)

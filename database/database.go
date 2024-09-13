package database

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
)

type owlDB struct {
	mu    sync.Mutex
	owlDB []database
}

// do we like this?
type database map[string][]*document.Document

func New() http.Handler {
	owldb := owlDB{
		owlDB: make([]database, 0),
	}

	slog.Info("server made")

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v1/{database}", owldb.addDatabase)
	//mux.HandleFunc("PUT /(.*)", owldb.addDatabase)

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

	db := database{name: make([]*document.Document, 0)}
	odb.owlDB = append(odb.owlDB, db)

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

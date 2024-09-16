package database

import (
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/document"
)

type owlDB struct {
	mu    sync.Mutex
	owlDB map[string]database
}

// do we like this?
type database struct {
	documents map[string]document.Document
}

func New() http.Handler {
	owldb := owlDB{
		owlDB: make(map[string]database, 0),
	}

	slog.Info("server made")

	mux := http.NewServeMux()
	mux.HandleFunc("PUT /v1/{database}", owldb.addDatabase)
	mux.HandleFunc("OPTIONS /v1/{database}", owldb.options)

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

	db := database{
		documents: make(map[string]document.Document, 0),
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

// options handles the OPTIONS request for the /todos resource
func (odb *owlDB) options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Allow", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

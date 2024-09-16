package document

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
)

type Document struct {
	mu          sync.Mutex
	content     []byte
	metadata    metadata
	Collections map[string]collection
}

type metadata struct {
	createdBy      string
	createdAt      int
	lastModifiedBy string
	lastModifiedAt int
}

type collection struct {
	documents map[string]Document
}

func (doc *Document) getDocument(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 3 {
		slog.Error("getDocument: invalid path", "path", path)
		http.Error(w, `"invalid Document Name"`, http.StatusBadRequest)
		return
	}

	name := path[2]

	doc.mu.Lock()
	defer doc.mu.Unlock()

	slog.Info("retrieveDocument", "name", name)

	// Return ToDo to the client
	jsonPath, err := json.Marshal(map[string]string{"uri": r.URL.Path})

	if err != nil {
		// This should never happen
		slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(jsonPath)
}

func (doc *Document) putDocument(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Content-Type", "application/json")

	path := strings.Split(r.URL.Path, "/")
	if len(path) != 3 {
		slog.Error("getDocument: invalid path", "path", path)
		http.Error(w, `"invalid Document Name"`, http.StatusBadRequest)
		return
	}

	name := path[2]

	doc.mu.Lock()
	defer doc.mu.Unlock()

	slog.Info("retrieveDocument", "name", name)

	// Return ToDo to the client
	jsonPath, err := json.Marshal(map[string]string{"uri": r.URL.Path})

	if err != nil {
		// This should never happen
		slog.Error("retrieveToDo: error marshaling Database", "Name", name, "error", err)
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return
	}

	w.WriteHeader(http.StatusCreated)
	w.Write(jsonPath)
}

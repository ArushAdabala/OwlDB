package databases

import (
	"cmp"
	"context"
	"encoding/json"
	"log/slog"
	"net/http"
	"strings"
	"sync"
)

type UpdateCheck[K cmp.Ordered, V any] func(key K, currValue V, exists bool) (newValue V, err error)

type Pair[K cmp.Ordered, V any] struct {
	Key   K
	Value V
}

// this will be the skip list format that both database and collections should implement eventually
type DBIndex[K cmp.Ordered, V any] interface {
	Upsert(key K, check UpdateCheck[K, V]) (updated bool, err error)
	Remove(key K) (removedValue V, removed bool)
	Find(key K) (foundValue V, found bool)
	Query(ctx context.Context, start K, end K) (results []Pair[K, V], err error)
}

type owlDB struct {
	mu    sync.Mutex
	owlDB map[string][]document
}

type document struct {
	content     []byte
	metadata    metadata
	Collections []collection
}

type metadata struct {
	createdBy      string
	createdAt      int
	lastModifiedBy string
	lastModifiedAt int
}

type collection struct {
	documents []document
}

func New() http.Handler {
	owldb := owlDB{
		owlDB: make(map[string][]document),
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

	odb.owlDB[name] = make([]document, 0)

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

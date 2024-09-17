package document

import (
	"encoding/json"
	"io"
	"log/slog"
	"net/http"
	"strings"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	//"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

type Document struct {
	Mu          sync.Mutex
	Content     []byte
	Metadata    Metadata
	Collections map[string]Collection
}

type StrippedDoc struct {
	Mu          sync.Mutex
	Content     []byte
	Collections map[string]Collection
}

type Metadata struct {
	CreatedBy      string
	CreatedAt      int
	LastModifiedBy string
	LastModifiedAt int
}

type Collection struct {
	Mu        sync.Mutex
	documents map[string]Document
}

func (doc *Document) Add(w http.ResponseWriter, r *http.Request) {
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

	// odb.owlDB[dbName].mu.Lock()
	// defer odb.owlDB[dbName].mu.Unlock()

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

	md := Metadata{
		CreatedBy:      "",
		CreatedAt:      5,
		LastModifiedBy: "",
		LastModifiedAt: 5,
	}

	odb.owlDB[dbName].documents[docName] = &Document{
		Content:     body,
		Collections: make(map[string]Collection),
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

func (doc *Document) Get(w http.ResponseWriter, r *http.Request) {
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

func (doc *Document) Options(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Access-Control-Allow-Origin", "*")
	w.Header().Set("Allow", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Methods", "GET, PUT")
	w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
	w.WriteHeader(http.StatusOK)
}

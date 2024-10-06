package database

import (
	"encoding/json"
	"fmt"
	"net/http"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

// A map of documents.
type Database struct {
	mu   sync.Mutex
	docs map[string]documentinterface.Document
	mux  *http.ServeMux
}

// Adds a new document to a database.
func (db Database) AddDocument(name string, doc documentinterface.Document) {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.docs[name] = doc
}

// Gets a document from a database.
func (db Database) GetDocument(w http.ResponseWriter, name string) map[string]any {
	db.mu.Lock()
	defer db.mu.Unlock()

	doc, ok := db.docs[name]
	if !ok {
		return nil
	}

	var jsonVal jsondata.JSONValue
	err := json.Unmarshal(doc.GetContent(), &jsonVal)
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	return map[string]any{
		"path": "/" + name,
		"doc":  jsonVal,
		"meta": map[string]any{
			"CreatedBy":      doc.GetCreatedBy(),
			"CreatedAt":      doc.GetCreatedAt(),
			"LastModifiedBy": doc.GetLastModifiedBy(),
			"LastModifiedAt": doc.GetLastModifiedAt(),
		},
	}
}

// Gets all documents from a database.
func (db Database) GetAllDocuments(w http.ResponseWriter) []map[string]any {
	db.mu.Lock()
	defer db.mu.Unlock()

	doclist := make([]map[string]any, 0)
	for docName, document := range db.docs {
		var jsonVal jsondata.JSONValue
		err := json.Unmarshal(document.GetContent(), &jsonVal)
		if err != nil {
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return nil
		}

		doclist = append(doclist, map[string]any{
			"path": "/" + docName,
			"doc":  jsonVal,
			"meta": map[string]any{
				"CreatedBy":      document.GetCreatedBy(),
				"CreatedAt":      document.GetCreatedAt(),
				"LastModifiedBy": document.GetLastModifiedBy(),
				"LastModifiedAt": document.GetLastModifiedAt(),
			},
		})
	}
	return doclist
}

// Factory for making database instances.
type dbFactory struct {
}

// Creates and returns a new instance of dbFactory.
func NewFactory() *dbFactory {
	odbf := &dbFactory{}
	return odbf
}

// Creates and returns a new database instance.
func (f dbFactory) CreateDatabase() databaseinterface.Database {
	newodb := Database{
		docs: make(map[string]documentinterface.Document),
	}

	return newodb
}

func (db Database) NewServeMux(name string, dbfunc func(http.ResponseWriter, *http.Request)) *http.ServeMux {
	db.mux = http.NewServeMux()
	db.mux.HandleFunc(fmt.Sprintf("/%s/", name), dbfunc) // not sure if this self invocation is what we want
	return db.mux
}

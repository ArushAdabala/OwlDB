// Package database implements the doccontainerinterface functions on the database
// structure which is capable of containing and modifying internal documents.
package database

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

// A Database is a structure which contains a map of documents.
type Database struct {
	mu   sync.Mutex // Control concurrent access.
	docs map[string]interfaces.Document
}

// AddDocument adds a new document to the database. If the document was not
// properly added to the database, it returns false.
func (db *Database) AddDocument(name string, doc interfaces.Document) bool {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.docs[name] = doc
	return db.docs[name] != nil
}

// GetDocObject returns the document object associated with name in
// the database. This is in contrast to GetDocument.
func (db *Database) GetDocObject(name string) interfaces.Document {
	db.mu.Lock()
	defer db.mu.Unlock()

	doc, ok := db.docs[name]
	if !ok {
		return nil
	}

	return doc
}

// GetDocument gets a document's contents from the database, and returns the mapping which
// should be marshalled and returned on a GET request. This is in contrast with GetDocObject.
func (db *Database) GetDocument(w http.ResponseWriter, name string) map[string]any {
	db.mu.Lock()
	defer db.mu.Unlock()

	doc, ok := db.docs[name]
	if !ok {
		return nil
	}

	var jsonVal jsondata.JSONValue
	err := json.Unmarshal(doc.GetContent(), &jsonVal)
	if err != nil {
		slog.Error("Errored while unmarshalling a single document", "doc contents", doc.GetContent(), "error", err.Error())
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	return map[string]any{
		"path": doc.GetReturnPath(),
		"doc":  jsonVal,
		"meta": map[string]any{
			"createdBy":      doc.GetCreatedBy(),
			"createdAt":      doc.GetCreatedAt(),
			"lastModifiedBy": doc.GetLastModifiedBy(),
			"lastModifiedAt": doc.GetLastModifiedAt(),
		},
	}
}

// GetAllDocuments gets all documents contained in the database's contents. This
// function's return value should be marshalled and returned to the caller of a GET request
// on a database.
func (db *Database) GetAllDocuments(w http.ResponseWriter) []map[string]any {
	db.mu.Lock()
	defer db.mu.Unlock()

	doclist := make([]map[string]any, 0)
	for _, document := range db.docs {
		var jsonVal jsondata.JSONValue
		slog.Info("The contents of the document existence: ", "doc contents", string(document.GetContent()), "reg contents", document.GetContent())
		err := json.Unmarshal(document.GetContent(), &jsonVal)
		if err != nil {
			slog.Error("Errored in the middle of unmarshalling for getting all documents", "jsonval contents", jsonVal, "error", err.Error())
			http.Error(w, `"internal server error"`, http.StatusInternalServerError)
			return nil
		}

		doclist = append(doclist, map[string]any{
			"path": document.GetReturnPath(),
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

// dbFactory is a factory for making database instances.
type dbFactory struct {
}

// NewFactory creates and returns a new instance of dbFactory.
func NewFactory() *dbFactory {
	dbf := &dbFactory{}
	return dbf
}

// CreateDatabase creates and returns a new database instance.
func (f dbFactory) CreateDatabase() interfaces.DocumentContainer {
	newdb := Database{
		docs: make(map[string]interfaces.Document),
	}

	return &newdb
}

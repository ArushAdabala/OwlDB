package database

import (
	"encoding/json"
	"log/slog"
	"net/http"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
)

// A map of documents.
type Database struct {
	mu   sync.Mutex // Control concurrent access.
	docs map[string]interfaces.Document
}

// Adds a new document to a database.
func (db *Database) AddDocument(name string, doc interfaces.Document) bool {
	db.mu.Lock()
	defer db.mu.Unlock()

	db.docs[name] = doc
	return db.docs[name] != nil
}

func (db *Database) GetDocObject(name string) interfaces.Document {
	db.mu.Lock()
	defer db.mu.Unlock()

	doc, ok := db.docs[name]
	if !ok {
		return nil
	}

	return doc
}

// Gets a document from a database.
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

// Gets all documents from a database.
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

// Factory for making database instances.
type dbFactory struct {
}

// Creates and returns a new instance of dbFactory.
func NewFactory() *dbFactory {
	dbf := &dbFactory{}
	return dbf
}

// Creates and returns a new database instance.
func (f dbFactory) CreateDatabase() interfaces.DocumentContainer {
	newdb := Database{
		docs: make(map[string]interfaces.Document),
	}

	return &newdb
}

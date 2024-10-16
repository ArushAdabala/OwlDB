package database

import (
	"context"
	"encoding/json"
	"log/slog"
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/jsondata"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

// Database struct that uses SkipList instead of map.
type Database struct {
	docs *skiplist.SkipList[string, interfaces.Document]
}

// Adds a new document to a database.
func (db *Database) AddDocument(name string, doc interfaces.Document) bool {
	updated, err := db.docs.Upsert(name, func(key string, currValue interfaces.Document, exists bool) (interfaces.Document, error) {
		return doc, nil
	})
	return updated && err == nil
}

// GetDocObject gets a document object from the skip list.
func (db *Database) GetDocObject(name string) interfaces.Document {
	val, found := db.docs.Find(name)
	if !found {
		return nil
	}
	return val
}

// Gets a document from a database.
func (db *Database) GetDocument(w http.ResponseWriter, name string) map[string]any {
	doc := db.GetDocObject(name)
	if doc == nil {
		http.Error(w, `"document not found"`, http.StatusNotFound)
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
	results, err := db.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]map[string]any, 0)
	for _, pair := range results {
		document := pair.Value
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
				"createdBy":      document.GetCreatedBy(),
				"createdAt":      document.GetCreatedAt(),
				"lastModifiedBy": document.GetLastModifiedBy(),
				"lastModifiedAt": document.GetLastModifiedAt(),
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
	return &dbFactory{}
}

// Creates and returns a new database instance.
func (f dbFactory) CreateDatabase() interfaces.DocumentContainer {
	newdb := Database{
		docs: skiplist.NewSkipList[string, interfaces.Document](16, 0.5),
	}

	return &newdb
}

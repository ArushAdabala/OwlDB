// Package database implements the doccontainerinterface functions on the database
// structure which is capable of containing and modifying internal documents.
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

// A Database is a structure that uses skiplist instead of map.
type Database struct {
	docs     *skiplist.SkipList[string, interfaces.Document]
	fullPath string
}

// AddDocument adds a new document to the database. If the document was not
// properly added to the database, it returns false.
func (db *Database) AddDocument(name string, doc interfaces.Document) bool {
	updated, err := db.docs.Upsert(name, func(key string, currValue interfaces.Document, exists bool) (interfaces.Document, error) {
		return doc, nil
	})
	return updated && err == nil
}

// GetDocObject returns the document object associated with name in
// the skiplist. This is in contrast to GetDocument.
func (db *Database) GetDocObject(name string) interfaces.Document {
	val, found := db.docs.Find(name)
	if !found {
		return nil
	}
	return val
}

// GetDocument gets a document's contents from the database, and returns the mapping which
// should be marshalled and returned on a GET request. This is in contrast with GetDocObject.
func (db *Database) GetDocument(w http.ResponseWriter, name string) []byte {
	doc := db.GetDocObject(name)
	if doc == nil {
		return nil
	}
	marshalled, err := doc.MarshalJSON()
	if err != nil {
		return nil
	}
	return marshalled
}

func (db *Database) GetAllDocObjs(w http.ResponseWriter) []interfaces.Document {
	results, err := db.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]interfaces.Document, 0)
	for _, pair := range results {
		document := pair.Value
		doclist = append(doclist, document)
	}
	return doclist
}

// GetAllDocuments gets all documents contained in the database's contents. This
// function's return value should be marshalled and returned to the caller of a GET request
// on a database.
func (db *Database) GetAllDocuments(w http.ResponseWriter) [][]byte {
	results, err := db.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([][]byte, 0)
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

		marshalled, err := document.MarshalJSON()
		if err != nil {
			return nil
		}
		doclist = append(doclist, marshalled)
	}
	return doclist
}

func (db *Database) GetFullPath() string {
	return db.fullPath
}

// dbFactory is a factory for making database instances.
type dbFactory struct {
}

// NewFactory creates and returns a new instance of dbFactory.
func NewFactory() *dbFactory {
	return &dbFactory{}
}

// CreateDatabase creates and returns a new database instance.
func (f dbFactory) CreateDatabase(fullPath string) interfaces.DocumentContainer {
	newdb := Database{
		docs:     skiplist.NewSkipList[string, interfaces.Document](16, 0.5),
		fullPath: fullPath,
	}

	return &newdb
}

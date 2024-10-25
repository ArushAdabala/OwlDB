// Package database implements the doccontainerinterface functions on the database
// structure which is capable of containing and modifying internal documents.
package database

import (
	"context"
	"errors"
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/containers"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
)

// A Database is a structure that uses skiplist instead of map.
type Database struct {
	docs     skiplistInterface.DBIndex[string, containers.Document]
	fullPath string
}

// AddDocument adds a new document to the database. If the document was not
// properly added to the database, it returns false.
func (db *Database) AddDocument(name string, doc containers.Document) bool {
	updated, err := db.docs.Upsert(name, func(key string, currValue containers.Document, exists bool) (containers.Document, error) {
		return doc, nil
	})
	return updated && err == nil
}

func (db *Database) UpdateDocument(name string, content []byte, schemaPath string, username string) (bool, error) {
	updated, err := db.docs.Upsert(name, func(key string, currValue containers.Document, exists bool) (containers.Document, error) {
		if !exists {
			return nil, errors.New("document not found")
		}
		err := currValue.ApplyPatches(content, schemaPath, username)
		if err != nil {
			return currValue, err
		}
		return currValue, nil
	})
	return updated, err
}

// DeleteDocument deletes the document associated with name from the database.
func (db *Database) DeleteDocument(name string) {
	db.docs.Remove(name)
}

// GetDocObject returns the document object associated with name in
// the skiplist. This is in contrast to GetDocument.
func (db *Database) GetDocObject(name string) containers.Document {
	val, found := db.docs.Find(name)
	if !found {
		return nil
	}
	return val
}

// GetDocument gets a document's contents from the database, and returns the mapping which
// should be marshalled and returned on a GET request. This is in contrast with GetDocObject.
func (db *Database) GetDocument(w http.ResponseWriter, name string) containers.DocContent {
	doc := db.GetDocObject(name)
	if doc == nil {
		return nil
	}
	return doc.Marshaller()
}

// GetAllDocObjs returns all document objects in
// the collection. This is in contrast to GetAllDocuments.
func (db *Database) GetAllDocObjs(w http.ResponseWriter) []containers.Document {
	results, err := db.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]containers.Document, 0)
	for _, pair := range results {
		document := pair.GetValue()
		doclist = append(doclist, document)
	}
	return doclist
}

// GetAllDocuments gets all documents contained in the database's contents. This
// function's return value should be marshalled and returned to the caller of a GET request
// on a database.
func (db *Database) GetAllDocuments(w http.ResponseWriter) []containers.DocContent {
	results, err := db.docs.Query(context.Background(), "", "�")
	if err != nil {
		http.Error(w, `"internal server error"`, http.StatusInternalServerError)
		return nil
	}

	doclist := make([]containers.DocContent, 0)
	for _, pair := range results {
		doc := pair.GetValue()
		if doc == nil {
			return nil
		}

		doclist = append(doclist, doc.Marshaller())

	}
	return doclist
}

// GetFullPath returns the full path for the database, which is used for keeping track
// of subscribers.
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
func (f dbFactory) CreateDatabase(fullPath string, docslfactory skiplistInterface.SkipListFactory[string, containers.Document]) containers.DocumentContainer {
	newdb := Database{
		docs:     docslfactory.CreateSkipList(16, 0.5),
		fullPath: fullPath,
	}

	return &newdb
}

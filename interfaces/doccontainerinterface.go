// Package interfaces defines the interfaces for the primary structures in the owlDB system,
// with functions to be implemented by those concrete structures for management and access purposes.
package interfaces

import (
	"net/http"
)

// Defines methods for requests regarding documents.
type DocumentContainer interface {
	AddDocument(name string, doc Document) bool
	GetDocument(w http.ResponseWriter, name string) map[string]any
	GetDocObject(name string) Document
	GetAllDocuments(w http.ResponseWriter) []map[string]any
}

// Defines methods for creating a new database.
type DatabaseFactory interface {
	CreateDatabase() DocumentContainer
}

// Defines methods for creating a new collection.
type CollectionFactory interface {
	CreateCollection() DocumentContainer
}

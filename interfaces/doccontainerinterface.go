// Package interfaces defines the interfaces for the primary structures in the owlDB system,
// with functions to be implemented by those concrete structures for management and access purposes.
package interfaces

import (
	"net/http"
)

// Defines methods for requests regarding documents.
type DocumentContainer interface {
	AddDocument(name string, doc Document) bool
	GetDocument(w http.ResponseWriter, name string) []byte
	GetDocObject(name string) Document
	GetAllDocuments(w http.ResponseWriter) [][]byte
	GetAllDocObjs(w http.ResponseWriter) []Document
	GetFullPath() string
}

type CollectionSubscription interface {
	Subscribe(token string)
	Notify()
}

// Defines methods for creating a new database.
type DatabaseFactory interface {
	CreateDatabase(fullPath string) DocumentContainer
}

// Defines methods for creating a new collection.
type CollectionFactory interface {
	CreateCollection(fullPath string) DocumentContainer
}

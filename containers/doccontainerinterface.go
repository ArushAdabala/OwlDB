// Package containers defines the interfaces for the primary structures in the owlDB system,
// with functions to be implemented by those concrete structures for management and access purposes.
package containers

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
)

// Defines methods for requests regarding documents.
type DocumentContainer interface {
	AddDocument(name string, doc Document) bool
	UpdateDocument(name string, content []byte, schemaPath string, username string) (bool, error)
	DeleteDocument(name string)
	GetDocument(w http.ResponseWriter, name string) DocContent
	GetDocObject(name string) Document
	GetAllDocuments(w http.ResponseWriter) []DocContent
	GetAllDocObjs(w http.ResponseWriter) []Document
	GetFullPath() string
}

// Defines methods for creating a new database.
type DatabaseFactory interface {
	CreateDatabase(fullPath string, docslfactory skiplistInterface.SkipListFactory[string, Document]) DocumentContainer
}

// Defines methods for creating a new collection.
type CollectionFactory interface {
	CreateCollection(fullPath string, docslfactory skiplistInterface.SkipListFactory[string, Document]) DocumentContainer
}

// Package containers defines the interfaces for the primary structures in the owlDB system,
// with functions to be implemented by those concrete structures for management and access purposes.
package containers

import (
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplistInterface"
)

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetReturnPath() string
	SetReturnPath(path string)
	GetCollection(name string) DocumentContainer
	AddCollection(name string, coll DocumentContainer)
	DeleteCollection(name string)
	GetFullPath() string
	SetFullPath(path string)
	Marshaller() DocContent
	ApplyPatches(patchJSONData []byte, schemaPath string, username string) error
}

// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte, returnPath, fullPath string, username string, docslfactory skiplistInterface.SkipListFactory[string, DocumentContainer]) Document
}

type DocContent interface {
	GetContentPath() string
}

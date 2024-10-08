package interfaces

import (
	"net/http"
)

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetCreatedBy() string
	GetCreatedAt() int
	GetLastModifiedBy() string
	GetLastModifiedAt() int
	GetReturnPath() string
	GetCollection(name string) DocumentContainer
	AddCollection(name string, coll DocumentContainer)
}

// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte, returnPath string) Document
}

type DocumentHTTP interface {
	NewServeMux(name string, docfunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
	HandleDoc(w http.ResponseWriter, r *http.Request, prevPath string)
}

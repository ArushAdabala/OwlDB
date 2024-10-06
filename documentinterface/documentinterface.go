package documentinterface

import "net/http"

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetCreatedBy() string
	GetCreatedAt() int
	GetLastModifiedBy() string
	GetLastModifiedAt() int
	NewServeMux(name string, docfunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
}

// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte) Document
}

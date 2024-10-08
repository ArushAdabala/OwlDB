package documentinterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/doccontainerinterface"
)

// Defines methods that a document must implement.
type Document interface {
	GetContent() []byte
	GetCreatedBy() string
	GetCreatedAt() int
	GetLastModifiedBy() string
	GetLastModifiedAt() int
	GetCollection(name string) doccontainerinterface.DocumentContainer
	AddCollection(name string, coll doccontainerinterface.DocumentContainer)
}

//	type CollectionMethods interface {
//		GetCollection(name string) doccontainerinterface.DocumentContainer
//		AddCollection(name string, coll doccontainerinterface.DocumentContainer)
//	}
//
// Defines the method to create a new document.
type DocumentFactory interface {
	CreateDocument(content []byte) Document
}

type DocumentHTTP interface {
	NewServeMux(name string, docfunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
	HandleDoc(w http.ResponseWriter, r *http.Request, prevPath string)
}

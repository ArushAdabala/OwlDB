package doccontainerinterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

// Defines methods for requests regarding documents.
type DocumentContainer interface { // can this be a document container instead? such that database and collection can both be of this type? but that is inheritance
	AddDocument(name string, doc documentinterface.Document)
	GetDocument(w http.ResponseWriter, name string) map[string]any
	GetDocObject(name string) documentinterface.Document
	GetAllDocuments(w http.ResponseWriter) []map[string]any
}

// Defines methods for creating a new database.
type DatabaseFactory interface {
	CreateDatabase() DocumentContainer
}

type CollectionFactory interface {
	CreateCollection() DocumentContainer
}

type DatabaseHTTP interface {
	NewServeMux(name string, dbfunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
	HandleDB(w http.ResponseWriter, r *http.Request)
}

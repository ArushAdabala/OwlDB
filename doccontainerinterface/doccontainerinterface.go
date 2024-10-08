package doccontainerinterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

// Reference to relevant methods of Document interface to prevent import cycles while hiding irrelevant logic
// type Document interface {
// 	AddCollection(name string, coll DocumentContainer)
// 	GetCollection(name string) DocumentContainer
// }

// Defines methods for requests regarding documents.
type DocumentContainer interface {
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

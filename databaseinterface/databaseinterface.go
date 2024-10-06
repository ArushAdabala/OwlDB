package databaseinterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

// Defines methods for requests regarding documents.
type Database interface {
	AddDocument(name string, doc documentinterface.Document)
	GetDocument(w http.ResponseWriter, name string) map[string]any
	GetAllDocuments(w http.ResponseWriter) []map[string]any
	NewServeMux(name string, dbfunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
}

// Defines methods for creating a new database.
type DatabaseFactory interface {
	CreateDatabase() Database
}

package databaseinterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

type Database interface {
	AddDocument(name string, doc documentinterface.Document)
	GetDocument(w http.ResponseWriter, name string) map[string]any
	GetAllDocuments(w http.ResponseWriter) []map[string]any
}

type DatabaseFactory interface {
	CreateDatabase() Database
}

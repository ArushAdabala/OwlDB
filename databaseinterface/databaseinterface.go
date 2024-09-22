package databaseinterface

import "github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"

type Database interface {
	AddDocument(name string, doc documentinterface.Document)
	GetDocument(name string) documentinterface.Document
	GetAllDocuments() map[string]documentinterface.Document
}

type DatabaseFactory interface {
	CreateDatabase() Database
}

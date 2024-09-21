package database

import (
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/documentinterface"
)

type Database struct {
	mu   sync.Mutex
	docs map[string]documentinterface.Document
}

func (db Database) AddDocument(name string, doc documentinterface.Document) {
	db.docs[name] = doc
}

func (db Database) GetDocument(name string) documentinterface.Document {
	return db.docs[name]
}

func (db Database) GetAllDocuments() map[string]documentinterface.Document {
	return db.docs
}

type dbFactory struct {
}

func NewFactory() *dbFactory {
	odbf := &dbFactory{}
	return odbf
}

func (f dbFactory) CreateDatabase() databaseinterface.Database {
	newodb := Database{
		docs: make(map[string]documentinterface.Document),
	}
	return newodb
}

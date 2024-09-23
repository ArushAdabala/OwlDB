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
	_, ok := db.docs[name]
	if !ok {
		return nil
	}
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

// UpdateCheck receives the name of the database you are trying to upsert, the current value associated
// (if any), and a boolean flag indicating whether a value exists that is associated with that key.
// If "exists" is false, then the current value would just be the zero value of type V.
// Right before doing the actual update or insert, the Upsert method should lock the node for the
// given key (if one was found) and then call the check function.
// The check function can either just return the desired value, no matter what,
// or can make a conditional decision on whether to return a value at all,
// or it can modify the current document.
// func (f dbFactory) UpdateCheck(name string, currValue databaseinterface.Database, exists bool) (newVal databaseinterface.Database, err error) {
// 	if !exists {
// 		newValue := f.CreateDatabase()
// 		return newValue, nil
// 	} else {
// 		return currValue, http.status
// 	}
// }

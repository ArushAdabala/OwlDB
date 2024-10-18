// Package odb implements the odbInterface functions on the owldb
// structure which is capable of containing and modifying internal databases.
package odb

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/interfaces"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/skiplist"
)

// The OwlDB structure contains a skip list of databases.
type OwlDB struct {
	dbs *skiplist.SkipList[string, interfaces.DocumentContainer]
	mux *http.ServeMux
}

// Adds a new database to OwlDB.
func (odb *OwlDB) AddDatabase(name string, db interfaces.DocumentContainer) bool {
	updated, err := odb.dbs.Upsert(name, func(key string, currValue interfaces.DocumentContainer, exists bool) (interfaces.DocumentContainer, error) {
		return db, nil
	})
	return updated && err == nil
}

func (odb *OwlDB) DeleteDatabase(name string) {
	odb.dbs.Remove(name)
}

// Gets a database from OwlDB.
func (odb *OwlDB) GetDatabase(name string) interfaces.DocumentContainer {
	val, found := odb.dbs.Find(name)
	if !found {
		return nil
	}
	return val
}

// Factory for making OwlDB instances.
type odbFactory struct {
}

// Creates and returns a new instance of odbFactory.
func NewFactory() *odbFactory {
	odbf := &odbFactory{}
	return odbf
}

// Creates and returns a new OwlDB instance.
func (f odbFactory) CreateOwlDB() odbInterface.OwlDB {
	newodb := OwlDB{
		dbs: skiplist.NewSkipList[string, interfaces.DocumentContainer](16, 0.5),
		mux: http.NewServeMux(),
	}

	return &newodb
}

// Creates a new ServeMux for OwlDB and sets up route and authentication handlers.
func (odb *OwlDB) NewServeMux(routeFunc, authFunc func(http.ResponseWriter, *http.Request)) *http.ServeMux {
	odb.mux = http.NewServeMux()
	odb.mux.HandleFunc("/v1/", routeFunc)
	odb.mux.HandleFunc("/auth", authFunc)
	return odb.mux
}

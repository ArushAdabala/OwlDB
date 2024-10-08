package owlDB

import (
	"net/http"
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/doccontainerinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
)

// OwlDB structure containing a map of databases.
type OwlDB struct {
	mu  sync.Mutex
	dbs map[string]doccontainerinterface.DocumentContainer
	mux *http.ServeMux
}

// Adds a new database to OwlDB.
func (odb OwlDB) AddDatabase(name string, db doccontainerinterface.DocumentContainer) {
	odb.mu.Lock()
	defer odb.mu.Unlock()

	odb.dbs[name] = db
}

// Gets a database from OwlDB.
func (odb OwlDB) GetDatabase(name string) doccontainerinterface.DocumentContainer {
	odb.mu.Lock()
	defer odb.mu.Unlock()

	return odb.dbs[name]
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
		dbs: make(map[string]doccontainerinterface.DocumentContainer),
		mux: http.NewServeMux(),
	}

	return newodb
}

func (odb OwlDB) NewServeMux(routeFunc, authFunc func(http.ResponseWriter, *http.Request)) *http.ServeMux {
	odb.mux = http.NewServeMux()
	odb.mux.HandleFunc("/v1/", routeFunc)
	odb.mux.HandleFunc("/auth", authFunc)
	return odb.mux
}

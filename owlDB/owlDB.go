package owlDB

import (
	"sync"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
	"github.com/RICE-COMP318-FALL24/owldb-p1group50/odbInterface"
)

type OwlDB struct {
	mu  sync.Mutex
	dbs map[string]databaseinterface.Database
}

func (odb OwlDB) AddDatabase(name string, db databaseinterface.Database) {
	odb.mu.Lock()
	defer odb.mu.Unlock()

	odb.dbs[name] = db
}

func (odb OwlDB) GetDatabase(name string) databaseinterface.Database {
	odb.mu.Lock()
	defer odb.mu.Unlock()

	return odb.dbs[name]
}

// func (odb OwlDB) Upsert(name string, check skiplist.UpdateCheck[string, databaseinterface.Database]) (updated bool, err error) {
// 	exists := odb.GetDatabase(name) != nil
// 	newVal, err := check(name, odb.GetDatabase(name), exists)
// 	if err != nil {
// 		return false, err
// 	}

// 	odb.AddDatabase(name, newVal)
// 	return true, nil
// }

type odbFactory struct {
}

func NewFactory() *odbFactory {
	odbf := &odbFactory{}
	return odbf
}

func (f odbFactory) CreateOwlDB() odbInterface.OwlDB {
	newodb := OwlDB{
		dbs: make(map[string]databaseinterface.Database),
	}
	return newodb
}

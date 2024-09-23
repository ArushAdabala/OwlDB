package odbInterface

import "github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"

// Defines methods for requests regarding databases.
type OwlDB interface {
	AddDatabase(name string, db databaseinterface.Database)
	GetDatabase(name string) databaseinterface.Database
}

// Defines method for creating a new OwlDB.
type OwlDBFactory interface {
	CreateOwlDB() OwlDB
}

package odbInterface

import "github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"

type OwlDB interface {
	AddDatabase(name string, db databaseinterface.Database)
	GetDatabase(name string) databaseinterface.Database
}

type OwlDBFactory interface {
	CreateOwlDB() OwlDB
}

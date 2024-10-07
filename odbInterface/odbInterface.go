package odbInterface

import (
	"net/http"

	"github.com/RICE-COMP318-FALL24/owldb-p1group50/databaseinterface"
)

// Defines methods for requests regarding databases.
type OwlDB interface {
	AddDatabase(name string, db databaseinterface.DocumentContainer)
	GetDatabase(name string) databaseinterface.DocumentContainer
	NewServeMux(routeFunc, authFunc func(http.ResponseWriter, *http.Request)) *http.ServeMux
}

// Defines method for creating a new OwlDB.
type OwlDBFactory interface {
	CreateOwlDB() OwlDB
}
